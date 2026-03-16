package sources

import (
	"encoding/json"
	"log"
	"strings"
)

const sinaNewsURL = "https://feed.mix.sina.com.cn/api/roll/get?pageid=153&lid=2509&k=&num=15&page=1"

func FetchSinaNews() []Item {
	body, err := HTTPGet(sinaNewsURL, nil)
	if err == nil {
		var resp struct {
			Result struct {
				Data []struct {
					Title string `json:"title"`
					URL   string `json:"url"`
				} `json:"data"`
			} `json:"result"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Result.Data) > 0 {
			items := make([]Item, 0, 15)
			for _, d := range resp.Result.Data {
				t := strings.TrimSpace(d.Title)
				if t != "" {
					items = append(items, Item{Title: t, URL: d.URL})
				}
				if len(items) >= 15 {
					break
				}
			}
			return items
		}
	}
	log.Println("[sina_news] 接口失败，降级 RSS")
	return ParseRSS("https://finance.sina.com.cn/rss/news.xml")
}
