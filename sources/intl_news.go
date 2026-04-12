package sources

import (
	"fmt"
	"log"
	"strings"

	"hotpush-go/translator"
)

// 国际媒体 RSS — 国内可直接访问，顺序即推送顺序
var intlSources = []struct {
	Name    string
	RSS     string
	Chinese bool
}{
	{"美联社", "https://rsshub.rssforever.com/apnews/topics/apf-topnews", false},
	{"俄塔社", "https://tass.com/rss/v2.xml", false},
	{"Fox News", "https://moxie.foxnews.com/google-publisher/world.xml", false},
	{"全球新闻", "https://globalnews.ca/feed/", false},
	{"联合早报", "https://www.zaobao.com.sg/rss/china", true},
}

const intlPerSource = 10 // 每个来源最多取条数

// FetchIntlNews 并发抓取，每个来源取前 10 条，英文标题批量翻译
func FetchIntlNews() []Item {
	type rawItem struct {
		title   string
		source  string
		url     string
		chinese bool
	}
	type result struct {
		source string
		items  []rawItem
		err    error
	}

	ch := make(chan result, len(intlSources))
	for _, src := range intlSources {
		src := src
		go func() {
			parsed := ParseRSS(src.RSS)
			if len(parsed) == 0 {
				ch <- result{source: src.Name, err: fmt.Errorf("RSS 为空")}
				return
			}
			// 每个来源只取前 intlPerSource 条
			if len(parsed) > intlPerSource {
				parsed = parsed[:intlPerSource]
			}
			items := make([]rawItem, 0, len(parsed))
			for _, p := range parsed {
				if p.Title == "" {
					continue
				}
				items = append(items, rawItem{
					title:   p.Title,
					source:  src.Name,
					url:     p.URL,
					chinese: src.Chinese,
				})
			}
			ch <- result{source: src.Name, items: items}
		}()
	}

	// 按来源顺序收集，保证每个来源都有代表
	sourceItems := make(map[string][]rawItem)
	for range intlSources {
		r := <-ch
		if r.err != nil {
			log.Printf("[intl_news] %s 失败: %v", r.source, r.err)
			continue
		}
		log.Printf("[intl_news] %s 获取 %d 条", r.source, len(r.items))
		sourceItems[r.source] = r.items
	}

	// 按来源定义顺序排列（美联社 → 俄塔社 → 全球新闻 → 联合早报）
	var raws []rawItem
	for _, src := range intlSources {
		if items, ok := sourceItems[src.Name]; ok {
			raws = append(raws, items...)
		}
	}

	if len(raws) == 0 {
		return nil
	}

	// 收集需要翻译的英文标题
	needTranslate := make([]int, 0, len(raws))
	originals := make([]string, 0, len(raws))
	for i, r := range raws {
		if !r.chinese {
			needTranslate = append(needTranslate, i)
			originals = append(originals, r.title)
		}
	}

	// 批量翻译
	var zhMap map[int]string
	if len(originals) > 0 {
		translated := translator.TranslateBatch(originals)
		zhMap = make(map[int]string, len(needTranslate))
		for j, idx := range needTranslate {
			if j < len(translated) && translated[j] != "" && translated[j] != raws[idx].title {
				zhMap[idx] = translated[j]
			}
		}
		log.Printf("[intl_news] 翻译 %d 条，成功 %d 条", len(originals), len(zhMap))
	}

	// 组装最终条目
	seen := make(map[string]bool)
	items := make([]Item, 0, len(raws))
	for i, r := range raws {
		dedupeKey := strings.ToLower(r.title[:min(20, len(r.title))])
		if seen[dedupeKey] {
			continue
		}
		seen[dedupeKey] = true

		title := r.title
		if zh, ok := zhMap[i]; ok {
			title = fmt.Sprintf("%s  %s", zh, r.title)
		}
		items = append(items, Item{
			Title: fmt.Sprintf("[%s] %s", r.source, title),
			URL:   r.url,
		})
	}

	log.Printf("[intl_news] 共获取 %d 条国际新闻", len(items))
	return items
}
