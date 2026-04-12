package config

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
)

// SourceConfig 单个数据源的推送配置
type SourceConfig struct {
	Webhooks []string `json:"webhooks"`
	Users    []string `json:"users"`
	Times    []string `json:"times"`
	MaxItems int      `json:"max_items"` // 0 = 不限
	Enabled  bool     `json:"enabled"`
}

// FundUserConfig 单个用户的基金推送配置
type FundUserConfig struct {
	UserID          string   `json:"user_id"`
	Funds           []string `json:"funds"`
	Times           []string `json:"times"`
	IncludeFinance  bool     `json:"include_finance"` // 是否同时推送股票涨跌榜
	Enabled         bool     `json:"enabled"`
}

// AppConfig 全局配置结构
type AppConfig struct {
	SharexmHost             string                  `json:"sharexm_host"`
	SharexmSecret           string                  `json:"sharexm_secret"`
	BaiduTranslateAppID     string                  `json:"baidu_translate_appid"`
	BaiduTranslateSecret    string                  `json:"baidu_translate_secret"`
	ZhihuCookie             string                  `json:"zhihu_cookie"`
	WeiboCookie             string                  `json:"weibo_cookie"`
	TwitterAPIIOKey         string                  `json:"twitterapi_io_key"`
	DedupFile               string                  `json:"dedup_file"`
	RsshubHosts             []string                `json:"rsshub_hosts"`
	GithubTrendingRSSURLs   []string                `json:"github_trending_rss_urls"`
	Proxy                   string                  `json:"proxy"` // 代理地址，如 http://127.0.0.1:10090
	Sources                 map[string]SourceConfig `json:"sources"`
	FundUsers               []FundUserConfig        `json:"fund_users"` // 基金个人推送
}

// Cfg 全局配置实例（启动时加载）
var Cfg AppConfig

// SourceNames 平台中文名（不放 JSON，代码维护）
var SourceNames = map[string]string{
	"weibo":           "微博热搜",
	"zhihu":           "知乎热榜",
	"bilibili":        "B站热搜",
	"sina_finance":    "股票·板块涨跌榜",
	"sina_news":       "新浪财经·财经头条",
	"github_trending": "GitHub Trending",
	"baidu_hot":       "百度热搜",
	"twitter_trending": "Twitter 热搜（美国）",
	"google_trending":  "谷歌热搜",
	"toutiao_hot":      "今日头条热榜",
	"douyin_hot":       "抖音热榜",
	"pengpai":          "澎湃新闻",
	"qq_news":          "腾讯新闻热点",
	"wy_news":          "网易新闻热点",
	"baidu_rd":         "百度热点",
	"wb_news":          "微博要闻",
	"huxiu":            "虎嗅",
	"gcores":           "机核",
	"zhihu_day":        "知乎日报",
	"36ke":             "36氪",
	"it_news":          "IT之家",
	"chongbluo":        "虫部落",
	"woshipm":          "人人都是产品经理",
	"tieba":            "百度贴吧热议",
	"v2ex":             "V2EX",
	"csdn":             "CSDN热榜",
	"douban":           "豆瓣热搜",
	"sougou":           "搜狗热搜",
	"acfun":            "AcFun日榜",
	"hupu":             "虎扑热帖",
	"quark":            "夸克热搜",
	"cctv":             "CCTV新闻",
	"renmin":           "人民网要闻",
	"souhu":            "搜狐新闻",
	"dongqiudi":        "懂球帝热门",
	"intl_news":        "国际新闻",
}

// Load 从指定路径加载配置文件
func Load(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("[config] 读取 %s 失败: %v", path, err)
	}
	// 去除 UTF-8 BOM
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.Unmarshal(data, &Cfg); err != nil {
		log.Fatalf("[config] 解析失败: %v", err)
	}
	if Cfg.DedupFile == "" {
		Cfg.DedupFile = "sent_items.json"
	}
	log.Printf("[config] 已加载 %s，共 %d 个数据源", path, len(Cfg.Sources))
}

// 以下为兼容旧代码的快捷访问变量（Load 后有效）

func SharexmHost() string          { return Cfg.SharexmHost }
func SharexmSecret() string        { return Cfg.SharexmSecret }
func BaiduTranslateAppID() string  { return Cfg.BaiduTranslateAppID }
func BaiduTranslateSecret() string { return Cfg.BaiduTranslateSecret }
func ZhihuCookie() string          { return Cfg.ZhihuCookie }
func WeiboCookie() string          { return Cfg.WeiboCookie }
func TwitterAPIIOKey() string      { return Cfg.TwitterAPIIOKey }
func RsshubHosts() []string        { return Cfg.RsshubHosts }
func DedupFile() string               { return Cfg.DedupFile }
func GithubTrendingRSSURLs() []string { return Cfg.GithubTrendingRSSURLs }
func Proxy() string                   { return Cfg.Proxy }
