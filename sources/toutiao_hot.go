package sources

import (
	"encoding/json"
	"log"
)

func FetchToutiaoHot() []Item {
	body, err := HTTPGet(
		"https://www.toutiao.com/hot-event/hot-board/?origin=toutiao_pc",
		map[string]string{
			"Referer": "https://www.toutiao.com/",
		},
	)
	if err != nil {
		log.Printf("[toutiao_hot] 请求失败: %v", err)
		return ParseRSSWithFallback("/toutiao/hot")
	}

	var resp struct {
		Data []struct {
			Title string `json:"Title"`
			URL   string `json:"Url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data) == 0 {
		log.Printf("[toutiao_hot] 解析失败，降级 RSSHub: %v", err)
		return ParseRSSWithFallback("/toutiao/hot")
	}

	items := make([]Item, 0, len(resp.Data))
	for _, d := range resp.Data {
		if d.Title == "" {
			continue
		}
		items = append(items, Item{Title: d.Title, URL: d.URL})
	}
	log.Printf("[toutiao_hot] 获取 %d 条", len(items))
	return items
}
