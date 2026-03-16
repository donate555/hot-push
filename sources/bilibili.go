package sources

import (
	"encoding/json"
	"fmt"
	"log"
)

func FetchBilibili() []Item {
	body, err := HTTPGet("https://app.bilibili.com/x/v2/search/trending/ranking", nil)
	if err == nil {
		var resp struct {
			Data struct {
				List []struct {
					Keyword string `json:"keyword"`
				} `json:"list"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Data.List) > 0 {
			items := make([]Item, 0, len(resp.Data.List))
			for _, i := range resp.Data.List {
				if i.Keyword != "" {
					items = append(items, Item{
						Title: i.Keyword,
						URL:   fmt.Sprintf("https://search.bilibili.com/all?keyword=%s", i.Keyword),
					})
				}
			}
			return items
		}
	}

	log.Println("[bilibili] 接口失败，降级 RSS")
	return ParseRSSWithFallback("/bilibili/hot-search")
}
