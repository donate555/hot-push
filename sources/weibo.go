package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"hotpush-go/config"
)

func FetchWeibo() []Item {
	headers := map[string]string{
		"Referer":          "https://weibo.com/",
		"X-Requested-With": "XMLHttpRequest",
		"Accept":           "application/json, text/plain, */*",
	}
	if config.WeiboCookie() != "" {
		headers["Cookie"] = config.WeiboCookie()
	}

	type entry struct {
		Word string `json:"word"`
		Note string `json:"note"`
	}
	toItems := func(list []entry) []Item {
		items := make([]Item, 0, len(list))
		for _, e := range list {
			title := e.Note
			if title == "" {
				title = e.Word
			}
			title = strings.ReplaceAll(title, " ", "")
			if title == "" {
				continue
			}
			word := strings.ReplaceAll(e.Word, " ", "%20")
			items = append(items, Item{
				Title: title,
				URL:   fmt.Sprintf("https://s.weibo.com/weibo?q=%%23%s%%23", word),
			})
		}
		return items
	}

	// 接口1：移动端热搜
	if body, err := HTTPGet("https://weibo.com/ajax/side/hotSearch", headers); err == nil {
		var resp struct {
			Data struct {
				Realtime []entry `json:"realtime"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Data.Realtime) > 0 {
			return toItems(resp.Data.Realtime)
		}
	}

	// 接口2：PC 端热搜榜
	if body, err := HTTPGet("https://weibo.com/ajax/statuses/hot_band", headers); err == nil {
		var resp struct {
			Data struct {
				BandList []entry `json:"band_list"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &resp) == nil && len(resp.Data.BandList) > 0 {
			return toItems(resp.Data.BandList)
		}
	}

	log.Println("[weibo] 接口失败，降级 RSS")
	return ParseRSSWithFallback("/weibo/search/hot")
}
