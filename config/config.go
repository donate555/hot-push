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
	UserID string   `json:"user_id"` // 享脉用户 ID
	Funds  []string `json:"funds"`   // 基金代码列表
	Times  []string `json:"times"`   // 推送时间点
	Enabled bool    `json:"enabled"`
}

// AppConfig 全局配置结构
type AppConfig struct {
	SharexmHost             string                  `json:"sharexm_host"`
	SharexmSecret           string                  `json:"sharexm_secret"`
	BaiduTranslateAppID     string                  `json:"baidu_translate_appid"`
	BaiduTranslateSecret    string                  `json:"baidu_translate_secret"`
	ZhihuCookie             string                  `json:"zhihu_cookie"`
	WeiboCookie             string                  `json:"weibo_cookie"`
	DedupFile               string                  `json:"dedup_file"`
	RsshubHosts             []string                `json:"rsshub_hosts"`
	GithubTrendingRSSURLs   []string                `json:"github_trending_rss_urls"`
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
func RsshubHosts() []string        { return Cfg.RsshubHosts }
func DedupFile() string               { return Cfg.DedupFile }
func GithubTrendingRSSURLs() []string { return Cfg.GithubTrendingRSSURLs }
