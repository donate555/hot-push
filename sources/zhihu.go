package sources

import (
	"encoding/json"
	"fmt"
	"log"

	"hotpush-go/config"
)

func FetchZhihu() []Item {
	headers := map[string]string{}
	if config.ZhihuCookie() != "" {
		headers["Cookie"] = config.ZhihuCookie()
	}

	body, err := HTTPGet(
		"https://www.zhihu.com/api/v3/feed/topstory/hot-lists/total?limit=50",
		headers,
	)
	if err == nil {
		var resp struct {
			Data []struct {
				Target struct {
					ID    int    `json:"id"`
					Title string `json:"title"`
				} `json:"target"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Data) > 0 {
			items := make([]Item, 0, len(resp.Data))
			for _, d := range resp.Data {
				if d.Target.Title != "" {
					items = append(items, Item{
						Title: d.Target.Title,
						URL:   fmt.Sprintf("https://www.zhihu.com/question/%d", d.Target.ID),
					})
				}
			}
			return items
		}
	}

	log.Println("[zhihu] 接口失败，降级 RSS")
	return ParseRSSWithFallback("/zhihu/hotlist")
}
