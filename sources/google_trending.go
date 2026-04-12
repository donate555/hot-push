package sources

import (
	"encoding/xml"
	"fmt"
	"log"

	"hotpush-go/translator"
)

// FetchGoogleTrending 获取谷歌热搜（美国）
// 数据源：trends.google.com RSS（geo=US）
func FetchGoogleTrending() []Item {
	body, err := HTTPGetWithTimeout("https://trends.google.com/trending/rss?geo=US", map[string]string{
		"Referer": "https://trends.google.com/",
	}, 20)
	if err != nil {
		log.Printf("[google_trending] 请求失败: %v", err)
		return nil
	}

	var feed googleTrendFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		log.Printf("[google_trending] 解析失败: %v", err)
		return nil
	}

	if len(feed.Items) == 0 {
		return nil
	}

	names := make([]string, 0, len(feed.Items))
	traffics := make([]string, 0, len(feed.Items))
	links := make([]string, 0, len(feed.Items))
	for _, item := range feed.Items {
		if item.Title == "" {
			continue
		}
		names = append(names, item.Title)
		traffics = append(traffics, item.Traffic)
		links = append(links, item.Link)
	}

	translated := translator.TranslateBatch(names)

	items := make([]Item, 0, len(names))
	for i, name := range names {
		title := name
		if i < len(translated) && translated[i] != "" && translated[i] != name {
			title = fmt.Sprintf("%s  %s", name, translated[i])
		}
		if i < len(traffics) && traffics[i] != "" {
			title += "  🔍" + traffics[i]
		}
		items = append(items, Item{
			Title: title,
			URL:   links[i],
		})
	}

	log.Printf("[google_trending] 获取 %d 条", len(items))
	return items
}

// Google Trends RSS 结构（带自定义命名空间 ht:）
type googleTrendFeed struct {
	XMLName xml.Name           `xml:"rss"`
	Items   []googleTrendItem  `xml:"channel>item"`
}

type googleTrendItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	Traffic string `xml:"approx_traffic"` // ht:approx_traffic
}
