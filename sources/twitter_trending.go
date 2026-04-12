package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"hotpush-go/config"
	"hotpush-go/translator"
)

// FetchTwitterTrending 获取 Twitter/X 美国热搜榜
// 主数据源：twitterapi.io（需配置 twitterapi_io_key）
// 降级方案：getdaytrends.com HTML 解析
func FetchTwitterTrending() []Item {
	if config.TwitterAPIIOKey() != "" {
		items := fetchTwitterTrendingByAPI()
		if len(items) > 0 {
			return items
		}
		log.Println("[twitter_trending] twitterapi.io 失败，降级 getdaytrends")
	}
	return fetchTwitterTrendingByHTML()
}

// ── twitterapi.io 主数据源 ────────────────────────────────────────

type twitterTrendResp struct {
	Status string `json:"status"`
	Trends []struct {
		Trend struct {
			Name string `json:"name"`
			Rank int    `json:"rank"`
		} `json:"trend"`
		MetaDesc string `json:"meta_description"`
	} `json:"trends"`
}

func fetchTwitterTrendingByAPI() []Item {
	// woeid=23424977 美国；woeid=1 全球
	apiURL := "https://api.twitterapi.io/twitter/trends?woeid=23424977&count=30"
	body, err := HTTPGet(apiURL, map[string]string{
		"X-API-Key": config.TwitterAPIIOKey(),
	})
	if err != nil {
		log.Printf("[twitter_trending] API 请求失败: %v", err)
		return nil
	}

	var resp twitterTrendResp
	if err := json.Unmarshal(body, &resp); err != nil || resp.Status != "success" {
		log.Printf("[twitter_trending] API 解析失败: %v body=%s", err, string(body[:min(200, len(body))]))
		return nil
	}

	names := make([]string, 0, len(resp.Trends))
	descs := make([]string, 0, len(resp.Trends))
	for _, t := range resp.Trends {
		if t.Trend.Name != "" {
			names = append(names, t.Trend.Name)
			descs = append(descs, t.MetaDesc)
		}
	}
	if len(names) == 0 {
		return nil
	}

	translated := translator.TranslateBatch(names)

	items := make([]Item, 0, len(names))
	for i, name := range names {
		title := name
		if i < len(translated) && translated[i] != "" && translated[i] != name {
			title = fmt.Sprintf("%s  %s", name, translated[i])
		}
		if i < len(descs) && descs[i] != "" {
			title += "  " + descs[i]
		}
		items = append(items, Item{
			Title: title,
			URL:   "https://x.com/search?q=" + url.QueryEscape(name) + "&src=trend_click",
		})
	}

	log.Printf("[twitter_trending] API 获取 %d 条", len(items))
	return items
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ── getdaytrends.com 降级方案 ─────────────────────────────────────

func fetchTwitterTrendingByHTML() []Item {
	body, err := HTTPGet("https://getdaytrends.com/united-states/", map[string]string{
		"Referer": "https://getdaytrends.com/",
	})
	if err != nil {
		log.Printf("[twitter_trending] getdaytrends 请求失败: %v", err)
		return nil
	}

	re := regexp.MustCompile(`<td class="main"><a[^>]+href="/united-states/trend/([^"]+)"[^>]*>([^<]+)</a>`)
	matches := re.FindAllSubmatch(body, -1)
	if len(matches) == 0 {
		log.Println("[twitter_trending] getdaytrends 未匹配到数据")
		return nil
	}

	names := make([]string, 0, len(matches))
	paths := make([]string, 0, len(matches))
	for _, m := range matches {
		rawPath, _ := url.PathUnescape(string(m[1]))
		name := strings.TrimSpace(string(m[2]))
		if name == "" {
			continue
		}
		names = append(names, name)
		paths = append(paths, rawPath)
	}

	translated := translator.TranslateBatch(names)

	items := make([]Item, 0, len(names))
	for i, name := range names {
		title := name
		if i < len(translated) && translated[i] != "" && translated[i] != name {
			title = fmt.Sprintf("%s  %s", name, translated[i])
		}
		items = append(items, Item{
			Title: title,
			URL:   "https://getdaytrends.com/united-states/trend/" + paths[i],
		})
	}

	log.Printf("[twitter_trending] getdaytrends 获取 %d 条", len(items))
	return items
}
