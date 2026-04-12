package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/robfig/cron/v3"

	"hotpush-go/config"
	"hotpush-go/formatter"
	"hotpush-go/pusher"
	"hotpush-go/sources"
)

// cronMu 保护 activeCron，热重载时替换
var cronMu sync.Mutex
var activeCron *cron.Cron

func setupLogger() {
	f, err := os.OpenFile("hotpush.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("[warn] 无法打开日志文件:", err)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stdout, f))
}

func fetchSource(sourceID string) (string, []sources.Item) {
	name := config.SourceNames[sourceID]
	if name == "" {
		name = sourceID
	}
	fn, ok := sources.SourceMap[sourceID]
	if !ok {
		return name, nil
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[%s] 抓取 panic: %v", name, r)
		}
	}()
	items := fn()

	// 按各 source 独立的 max_items 截断
	cfg := config.Cfg.Sources[sourceID]
	if cfg.MaxItems > 0 && len(items) > cfg.MaxItems {
		items = items[:cfg.MaxItems]
	}
	log.Printf("[%s] 抓取到 %d 条", name, len(items))
	return name, items
}

func runSource(sourceID string) {
	cfg, ok := config.Cfg.Sources[sourceID]
	if !ok || !cfg.Enabled {
		return
	}
	if len(cfg.Webhooks) == 0 && len(cfg.Users) == 0 {
		return
	}

	name, items := fetchSource(sourceID)
	if len(items) == 0 {
		return
	}

	content := formatter.FormatSource(sourceID, name, items)
	if pusher.PushToTargets(content, cfg.Webhooks, cfg.Users) {
		log.Printf("[%s] 推送 %d 条成功", name, len(items))
	} else {
		log.Printf("[%s] 推送失败", name)
	}
}

// sourceOrder 定义榜单推送顺序，未在列表中的排在最后
var sourceOrder = []string{
	"intl_news",
	"github_trending",
	"zhihu",
	"douyin_hot",
	"bilibili",
	"weibo",
	"baidu_hot",
	"qq_news",
	"sina_news",
	"sina_finance",
	"toutiao_hot",
	"zhihu_day",
	"pengpai",
	"wy_news",
	"baidu_rd",
	"wb_news",
	"huxiu",
	"gcores",
	"36ke",
	"it_news",
	"chongbluo",
	"woshipm",
	"twitter_trending",
	"google_trending",
}

func runAll(sourceIDs []string) {
	if len(sourceIDs) == 0 {
		ordered := make([]string, 0)
		inOrder := make(map[string]bool)
		for _, id := range sourceOrder {
			if cfg, ok := config.Cfg.Sources[id]; ok && cfg.Enabled {
				ordered = append(ordered, id)
				inOrder[id] = true
			}
		}
		for id, cfg := range config.Cfg.Sources {
			if cfg.Enabled && !inOrder[id] {
				ordered = append(ordered, id)
			}
		}
		sourceIDs = ordered
	}
	log.Printf("开始推送: %v", sourceIDs)

	// 并发抓取所有 source
	type fetchResult struct {
		id      string
		name    string
		items   []sources.Item
	}
	resultCh := make(chan fetchResult, len(sourceIDs))

	for _, id := range sourceIDs {
		cfg, ok := config.Cfg.Sources[id]
		if !ok || !cfg.Enabled {
			continue
		}
		if len(cfg.Webhooks) == 0 && len(cfg.Users) == 0 {
			continue
		}
		id := id
		go func() {
			name, items := fetchSource(id)
			resultCh <- fetchResult{id: id, name: name, items: items}
		}()
	}

	// 等待所有并发抓取完成，按 sourceIDs 顺序收集结果
	resultMap := make(map[string]fetchResult)
	pending := 0
	for _, id := range sourceIDs {
		cfg, ok := config.Cfg.Sources[id]
		if !ok || !cfg.Enabled {
			continue
		}
		if len(cfg.Webhooks) == 0 && len(cfg.Users) == 0 {
			continue
		}
		pending++
	}
	for i := 0; i < pending; i++ {
		r := <-resultCh
		resultMap[r.id] = r
	}

	// 按顺序分组推送
	type targetKey struct{ webhooks, users string }
	type group struct {
		webhooks []string
		users    []string
		contents []string
	}
	groups := make(map[targetKey]*group)
	order := []targetKey{}

	for _, id := range sourceIDs {
		r, ok := resultMap[id]
		if !ok || len(r.items) == 0 {
			continue
		}
		cfg := config.Cfg.Sources[id]
		content := formatter.FormatSource(id, r.name, r.items)
		if content == "" {
			continue
		}

		wKey := strings.Join(cfg.Webhooks, ",")
		uKey := strings.Join(cfg.Users, ",")
		if id == "intl_news" {
			uKey = "intl:" + uKey
			wKey = "intl:" + wKey
		}
		key := targetKey{wKey, uKey}

		if _, exists := groups[key]; !exists {
			groups[key] = &group{webhooks: cfg.Webhooks, users: cfg.Users}
			order = append(order, key)
		}
		groups[key].contents = append(groups[key].contents, content)
	}

	// 按分组推送
	for _, key := range order {
		g := groups[key]
		merged := strings.Join(g.contents, "\n---\n\n")
		if pusher.PushToTargets(merged, g.webhooks, g.users) {
			log.Printf("[merged] 推送 %d 个榜单成功 -> webhooks:%v users:%v", len(g.contents), g.webhooks, g.users)
		} else {
			log.Printf("[merged] 推送失败 -> webhooks:%v users:%v", g.webhooks, g.users)
		}
	}
}

// runFundUser 推送单个用户的基金涨跌（可选同时推送股票涨跌榜）
func runFundUser(u config.FundUserConfig) {
	if !u.Enabled || u.UserID == "" {
		return
	}

	var parts []string

	// 股票涨跌榜
	if u.IncludeFinance {
		_, financeItems := fetchSource("sina_finance")
		if len(financeItems) > 0 {
			content := formatter.FormatSource("sina_finance", config.SourceNames["sina_finance"], financeItems)
			if content != "" {
				parts = append(parts, content)
			}
		}
	}

	// 基金
	if len(u.Funds) > 0 {
		data := sources.FetchFund(u.Funds)
		if len(data) > 0 {
			items := make([]formatter.FundItem, 0, len(data))
			for _, d := range data {
				items = append(items, formatter.FundItem{
					Code:          d.Code,
					Name:          d.Name,
					NetValue:      d.NetValue,
					ChangePercent: d.ChangePercent,
					ChangeAmount:  d.ChangeAmount,
					IsUp:          d.IsUp,
				})
			}
			parts = append(parts, formatter.FormatFund(items))
		}
	}

	if len(parts) == 0 {
		log.Printf("[fund] 用户 %s 无数据", u.UserID)
		return
	}

	content := strings.Join(parts, "\n---\n\n")
	if pusher.SendToUsers([]string{u.UserID}, content) {
		log.Printf("[fund] 用户 %s 推送成功（%d 个模块）", u.UserID, len(parts))
	} else {
		log.Printf("[fund] 用户 %s 推送失败", u.UserID)
	}
}

// watchConfig 监听配置文件变化，变化时重新加载并重建 cron
func watchConfig(cfgFile string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("[config] 无法创建文件监听器: %v", err)
		return
	}
	if err := watcher.Add(cfgFile); err != nil {
		log.Printf("[config] 无法监听 %s: %v", cfgFile, err)
		watcher.Close()
		return
	}
	log.Printf("[config] 已监听 %s，修改后自动生效", cfgFile)
	go func() {
		defer watcher.Close()
		var debounce *time.Timer
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				// Write 或 Create（部分编辑器先删后建）
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					if debounce != nil {
						debounce.Stop()
					}
					debounce = time.AfterFunc(500*time.Millisecond, func() {
						log.Println("[config] 检测到配置变更，重新加载...")
						config.Load(cfgFile)
						reloadCron()
						log.Println("[config] 配置已热重载")
					})
				}
				// 某些编辑器会 rename，需要重新 Add
				if event.Has(fsnotify.Rename) || event.Has(fsnotify.Remove) {
					time.Sleep(200 * time.Millisecond)
					_ = watcher.Add(cfgFile)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("[config] 监听错误: %v", err)
			}
		}
	}()
}

// reloadCron 停止旧 cron，用新配置启动新 cron
func reloadCron() {
	cronMu.Lock()
	defer cronMu.Unlock()
	if activeCron != nil {
		activeCron.Stop()
	}
	activeCron = setupCron()
	activeCron.Start()
}

func startHTTPServer(port string, cfgFile string) {
	http.HandleFunc("/reload", func(w http.ResponseWriter, r *http.Request) {
		log.Println("[http] 收到手动重载请求")
		config.Load(cfgFile)
		reloadCron()
		log.Println("[http] 配置已手动重载")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"ok":true,"msg":"config reloaded"}`)
	})
	http.HandleFunc("/push", func(w http.ResponseWriter, r *http.Request) {
		log.Println("[http] 收到手动触发请求，开始全量推送")
		go func() {
			runAll(nil)
			for _, u := range config.Cfg.FundUsers {
				runFundUser(u)
			}
		}()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"ok":true,"msg":"push triggered"}`)
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	addr := ":" + port
	log.Printf("[http] 监听 %s，访问 /push 触发全量推送", addr)
	go func() {
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("[http] 启动失败: %v", err)
		}
	}()
}

func setupCron() *cron.Cron {
	timeMap := make(map[string][]string)
	for id, cfg := range config.Cfg.Sources {
		if !cfg.Enabled {
			continue
		}
		for _, t := range cfg.Times {
			timeMap[t] = append(timeMap[t], id)
		}
	}

	c := cron.New(cron.WithSeconds())
	for t, ids := range timeMap {
		parts := strings.SplitN(t, ":", 2)
		if len(parts) != 2 {
			continue
		}
		expr := fmt.Sprintf("0 %s %s * * *", parts[1], parts[0])
		snapshot := make([]string, len(ids))
		copy(snapshot, ids)
		tCopy := t
		c.AddFunc(expr, func() {
			log.Printf("定时触发 %s: %v", tCopy, snapshot)
			runAll(snapshot)
		})
		log.Printf("已注册定时任务 %s -> %v", t, ids)
	}

	// 基金用户定时任务
	for i, u := range config.Cfg.FundUsers {
		if !u.Enabled {
			continue
		}
		uCopy := u
		for _, t := range u.Times {
			parts := strings.SplitN(t, ":", 2)
			if len(parts) != 2 {
				continue
			}
			expr := fmt.Sprintf("0 %s %s * * *", parts[1], parts[0])
			tCopy := t
			c.AddFunc(expr, func() {
				log.Printf("基金定时触发 %s 用户 %s", tCopy, uCopy.UserID)
				runFundUser(uCopy)
			})
		}
		log.Printf("已注册基金定时任务 用户%d(%s): %v", i, u.UserID, u.Times)
	}

	return c
}

func main() {
	cfgFile := flag.String("config", "config.json", "配置文件路径")
	nowFlag := flag.Bool("now", false, "立即推送所有启用平台")
	sourceFlag := flag.String("source", "", "指定平台，逗号分隔")
	fundFlag := flag.Bool("fund", false, "立即推送所有用户基金")
	portFlag := flag.String("port", "8080", "HTTP 监听端口（0 = 不启动）")
	testFlag := flag.Bool("test", false, "测试模式：每个平台只取3条，快速验证所有平台")
	flag.Parse()

	config.Load(*cfgFile)
	setupLogger()

	// 如果配置了代理，设置环境变量供 http.ProxyFromEnvironment 使用
	if p := config.Proxy(); p != "" {
		os.Setenv("HTTP_PROXY", p)
		os.Setenv("HTTPS_PROXY", p)
		log.Printf("[proxy] 已设置代理: %s", p)
	}

	var sourceIDs []string
	if *sourceFlag != "" {
		for _, s := range strings.Split(*sourceFlag, ",") {
			s = strings.TrimSpace(s)
			if s != "" {
				sourceIDs = append(sourceIDs, s)
			}
		}
	}

	// --fund 单独推基金
	if *fundFlag {
		for _, u := range config.Cfg.FundUsers {
			runFundUser(u)
		}
		return
	}

	// --test 测试模式：强制每个 source max_items=3，推所有启用平台
	if *testFlag {
		for id, cfg := range config.Cfg.Sources {
			if cfg.Enabled {
				cfg.MaxItems = 3
				config.Cfg.Sources[id] = cfg
			}
		}
		runAll(nil)
		return
	}

	if *nowFlag || len(sourceIDs) > 0 {
		runAll(sourceIDs)
		if *nowFlag {
			for _, u := range config.Cfg.FundUsers {
				runFundUser(u)
			}
		}
		return
	}

	cronMu.Lock()
	activeCron = setupCron()
	activeCron.Start()
	cronMu.Unlock()

	watchConfig(*cfgFile)

	if *portFlag != "0" {
		startHTTPServer(*portFlag, *cfgFile)
	}
	log.Println("定时任务已启动，等待触发...")
	runAll(nil)
	for _, u := range config.Cfg.FundUsers {
		runFundUser(u)
	}
	select {}
}
