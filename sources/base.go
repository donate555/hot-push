package sources

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"hotpush-go/config"
)

// Item 标准热榜条目
type Item struct {
	Title string
	URL   string
}

var defaultHeaders = map[string]string{
	"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36",
}

// httpClient 默认客户端，自动读取系统代理（HTTP_PROXY / HTTPS_PROXY）
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
	},
}

// HTTPGet 发起 GET 请求，返回响应体字节
func HTTPGet(url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range defaultHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// rssChannel RSS 2.0 结构
type rssChannel struct {
	XMLName xml.Name    `xml:"rss"`
	Items   []rssItem   `xml:"channel>item"`
}

type rssItem struct {
	Title string `xml:"title"`
	Link  string `xml:"link"`
}

// atomFeed Atom 结构
type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title string     `xml:"title"`
	Link  atomLink   `xml:"link"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
}

// ParseRSS 解析 RSS/Atom URL
func ParseRSS(url string) []Item {
	body, err := HTTPGet(url, nil)
	if err != nil {
		log.Printf("[rss] %s 失败: %v", url, err)
		return nil
	}

	// 尝试 RSS 2.0
	var rss rssChannel
	if err := xml.Unmarshal(body, &rss); err == nil && len(rss.Items) > 0 {
		items := make([]Item, 0, len(rss.Items))
		for _, i := range rss.Items {
			t := strings.TrimSpace(i.Title)
			if t != "" {
				items = append(items, Item{Title: t, URL: strings.TrimSpace(i.Link)})
			}
		}
		return items
	}

	// 尝试 Atom
	var atom atomFeed
	if err := xml.Unmarshal(body, &atom); err == nil && len(atom.Entries) > 0 {
		items := make([]Item, 0, len(atom.Entries))
		for _, e := range atom.Entries {
			t := strings.TrimSpace(e.Title)
			if t != "" {
				items = append(items, Item{Title: t, URL: e.Link.Href})
			}
		}
		return items
	}

	log.Printf("[rss] 解析失败: %s", url)
	return nil
}

// ParseRSSWithFallback 尝试多个 RSSHub 实例
func ParseRSSWithFallback(path string) []Item {
	for _, host := range config.RsshubHosts() {
		url := strings.TrimRight(host, "/") + path
		items := ParseRSS(url)
		if len(items) > 0 {
			log.Printf("[rss] 使用 %s 成功", host)
			return items
		}
	}
	return nil
}

// HTTPGetWithTimeout 发起 GET 请求，支持自定义超时（秒），自动读取系统代理
func HTTPGetWithTimeout(url string, headers map[string]string, timeoutSec int) ([]byte, error) {
	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
		},
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range defaultHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}
