package sources

import (
	"encoding/json"
	"log"
)

// FetchBaiduHot 获取百度热搜榜
// 主数据源：百度热搜 JSON API
// 降级方案：RSSHub
func FetchBaiduHot() []Item {
	items := fetchBaiduHotAPI()
	if len(items) > 0 {
		return items
	}
	log.Println("[baidu_hot] API 失败，尝试 RSSHub 降级")
	return ParseRSSWithFallback("/baidu/hot-search")
}

// 实际结构：data.cards[0].content[0].content = []hotEntry
type baiduHotResp struct {
	Data struct {
		Cards []struct {
			Content []struct {
				Content json.RawMessage `json:"content"`
			} `json:"content"`
		} `json:"cards"`
	} `json:"data"`
}

type baiduHotEntry struct {
	Word  string `json:"word"`
	URL   string `json:"url"`
	Index int    `json:"index"`
	IsTop bool   `json:"isTop"`
}

func fetchBaiduHotAPI() []Item {
	url := "https://top.baidu.com/api/board?platform=wise&tab=realtime"
	body, err := HTTPGet(url, map[string]string{
		"Referer": "https://top.baidu.com/board?tab=realtime",
	})
	if err != nil {
		log.Printf("[baidu_hot] 请求失败: %v", err)
		return nil
	}

	var resp baiduHotResp
	if err := json.Unmarshal(body, &resp); err != nil {
		log.Printf("[baidu_hot] 解析失败: %v", err)
		return nil
	}

	if len(resp.Data.Cards) == 0 || len(resp.Data.Cards[0].Content) == 0 {
		log.Println("[baidu_hot] 数据为空")
		return nil
	}

	var entries []baiduHotEntry
	if err := json.Unmarshal(resp.Data.Cards[0].Content[0].Content, &entries); err != nil {
		log.Printf("[baidu_hot] 条目解析失败: %v", err)
		return nil
	}

	items := make([]Item, 0, len(entries))
	for _, e := range entries {
		if e.Word == "" {
			continue
		}
		items = append(items, Item{
			Title: e.Word,
			URL:   e.URL,
		})
	}

	if len(items) == 0 {
		return nil
	}
	log.Printf("[baidu_hot] 获取 %d 条", len(items))
	return items
}
