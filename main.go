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
	"hotpush-go/dedup"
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

	newItems := dedup.FilterNew(sourceID, items)
	if len(newItems) == 0 {
		log.Printf("[%s] 无新内容", name)
		return
	}

	content := formatter.FormatSource(sourceID, name, newItems)
	if pusher.PushToTargets(content, cfg.Webhooks, cfg.Users) {
		dedup.MarkSent(sourceID, newItems)
		log.Printf("[%s] 推送 %d 条成功", name, len(newItems))
	} else {
		log.Printf("[%s] 推送失败", name)
	}
}

func runAll(sourceIDs []string) {
	if len(sourceIDs) == 0 {
		for id, cfg := range config.Cfg.Sources {
			if cfg.Enabled {
				sourceIDs = append(sourceIDs, id)
			}
		}
	}
	log.Printf("开始推送: %v", sourceIDs)
	for _, id := range sourceIDs {
		runSource(id)
	}
}

// runFundUser 推送单个用户的基金涨跌
func runFundUser(u config.FundUserConfig) {
	if !u.Enabled || len(u.Funds) == 0 || u.UserID == "" {
		return
	}
	data := sources.FetchFund(u.Funds)
	if len(data) == 0 {
		log.Printf("[fund] 用户 %s 无基金数据", u.UserID)
		return
	}
	// 转换为 formatter.FundItem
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
	content := formatter.FormatFund(items)
	if pusher.SendToUsers([]string{u.UserID}, content) {
		log.Printf("[fund] 用户 %s 推送 %d 只基金成功", u.UserID, len(items))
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

func startHTTPServer(port string) {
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
			for _, id := range snapshot {
				runSource(id)
			}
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
	flag.Parse()

	config.Load(*cfgFile)
	setupLogger()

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
		startHTTPServer(*portFlag)
	}
	log.Println("定时任务已启动，等待触发...")
	runAll(nil)
	for _, u := range config.Cfg.FundUsers {
		runFundUser(u)
	}
	select {}
}
