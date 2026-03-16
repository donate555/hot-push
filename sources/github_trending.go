package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"hotpush-go/translator"
)

// FetchGithubTrending 获取今日 GitHub Trending（今日新增 star 最多）
// 主数据源：OSSInsight API（国内可访问，真实今日涨星排行）
// 降级方案：GitHub Search API（star 总数排行，非真实 trending）
func FetchGithubTrending() []Item {
	items := fetchByOSSInsight()
	if len(items) > 0 {
		return items
	}
	log.Println("[github_trending] OSSInsight 失败，尝试 Search API 降级")
	return fetchBySearchAPI()
}

// ── OSSInsight API（主数据源）────────────────────────────────────
// https://ossinsight.io 是 PingCAP 开源的 GitHub 数据分析平台
// stars 字段 = 过去 24h 新增 star 数，即真实 trending 热度

type ossInsightResp struct {
	Data struct {
		Rows []struct {
			RepoName    string `json:"repo_name"`
			Language    string `json:"primary_language"`
			Description string `json:"description"`
			Stars       string `json:"stars"`
		} `json:"rows"`
	} `json:"data"`
}

func fetchByOSSInsight() []Item {
	url := "https://api.ossinsight.io/v1/trends/repos?period=past_24_hours&limit=25"
	body, err := HTTPGet(url, map[string]string{
		"Referer": "https://ossinsight.io/",
	})
	if err != nil {
		log.Printf("[github_trending] OSSInsight 请求失败: %v", err)
		return nil
	}

	var result ossInsightResp
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[github_trending] OSSInsight 解析失败: %v", err)
		return nil
	}
	rows := result.Data.Rows
	if len(rows) == 0 {
		return nil
	}

	// 批量翻译描述
	descs := make([]string, len(rows))
	for i, r := range rows {
		descs[i] = r.Description
	}
	translated := translator.TranslateBatch(descs)

	items := make([]Item, 0, len(rows))
	for i, r := range rows {
		lang := ""
		if r.Language != "" {
			lang = " [" + r.Language + "]"
		}
		stars := ""
		if r.Stars != "" && r.Stars != "0" {
			stars = " ⭐+" + r.Stars
		}
		desc := ""
		if i < len(translated) && translated[i] != "" {
			desc = "  " + translated[i]
		} else if r.Description != "" {
			desc = "  " + r.Description
		}
		items = append(items, Item{
			Title: fmt.Sprintf("%s%s%s%s", r.RepoName, stars, lang, desc),
			URL:   "https://github.com/" + r.RepoName,
		})
	}
	log.Printf("[github_trending] OSSInsight 获取 %d 条", len(items))
	return items
}

// ── GitHub Search API（降级方案）─────────────────────────────────

type ghRepo struct {
	FullName    string `json:"full_name"`
	HTMLURL     string `json:"html_url"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Language    string `json:"language"`
}

func fetchBySearchAPI() []Item {
	since := time.Now().AddDate(0, 0, -3).Format("2006-01-02")
	url := fmt.Sprintf(
		"https://api.github.com/search/repositories?q=pushed:>%s+stars:>100&sort=stars&order=desc&per_page=20",
		since,
	)
	body, err := HTTPGet(url, map[string]string{
		"Accept": "application/vnd.github.v3+json",
	})
	if err != nil {
		log.Printf("[github_trending] Search API 失败: %v", err)
		return nil
	}

	var result struct {
		Items []ghRepo `json:"items"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}

	descs := make([]string, len(result.Items))
	for i, r := range result.Items {
		descs[i] = r.Description
	}
	translated := translator.TranslateBatch(descs)

	items := make([]Item, 0, len(result.Items))
	for i, r := range result.Items {
		lang := ""
		if r.Language != "" {
			lang = " [" + r.Language + "]"
		}
		desc := ""
		if i < len(translated) && translated[i] != "" {
			desc = "  " + translated[i]
		} else if r.Description != "" {
			desc = "  " + r.Description
		}
		items = append(items, Item{
			Title: fmt.Sprintf("%s ⭐%s%s%s", r.FullName, fmtStars(r.Stars), lang, desc),
			URL:   r.HTMLURL,
		})
	}
	return items
}

func fmtStars(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}
