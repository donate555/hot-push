package sources

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"
)

// ── 工具函数 ─────────────────────────────────────────────────────

func extractRegex(body []byte, pattern string) [][]string {
	re := regexp.MustCompile(pattern)
	return re.FindAllStringSubmatch(string(body), -1)
}

// ── 抖音（直接 API，比 vhan 更稳定）────────────────────────────

func FetchDouyinHotDirect() []Item {
	body, err := HTTPGet("https://www.iesdouyin.com/web/api/v2/hotsearch/billboard/word/", map[string]string{
		"Referer": "https://www.douyin.com/",
	})
	if err != nil {
		log.Printf("[douyin] 直接 API 失败: %v，降级 vhan", err)
		return FetchDouyinHot()
	}
	var resp struct {
		WordList []struct {
			Word     string  `json:"word"`
			HotValue float64 `json:"hot_value"`
		} `json:"word_list"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.WordList) == 0 {
		log.Printf("[douyin] 解析失败，降级 vhan")
		return FetchDouyinHot()
	}
	items := make([]Item, 0, len(resp.WordList))
	for _, w := range resp.WordList {
		title := w.Word
		if w.HotValue > 0 {
			title += fmt.Sprintf("  🔥%.1f万", w.HotValue/10000)
		}
		items = append(items, Item{Title: title, URL: "https://www.douyin.com/search/" + url.QueryEscape(w.Word)})
	}
	log.Printf("[douyin] 直接 API 获取 %d 条", len(items))
	return items
}

// ── 百度贴吧 ─────────────────────────────────────────────────────

func FetchTieba() []Item {
	body, err := HTTPGet("https://tieba.baidu.com/c/f/pc/homeSidebarRight?subapp_type=pc&_client_type=20&sign=e9b101df871c39eedcf9a232c2d26ec8", nil)
	if err != nil {
		log.Printf("[tieba] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/tieba/hot")
	}
	var resp struct {
		Data struct {
			HotTopicList []struct {
				TopicName  string `json:"topic_name"`
				TopicID    int64  `json:"topic_id"`
				DiscussNum int64  `json:"discuss_num"`
			} `json:"hot_topic_list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data.HotTopicList) == 0 {
		log.Printf("[tieba] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/tieba/hot")
	}
	items := make([]Item, 0, len(resp.Data.HotTopicList))
	for _, t := range resp.Data.HotTopicList {
		title := t.TopicName
		if t.DiscussNum > 0 {
			title += fmt.Sprintf("  🔥%.1f万", float64(t.DiscussNum)/10000)
		}
		link := fmt.Sprintf("https://tieba.baidu.com/hottopic/browse/hottopic?topic_id=%d&topic_name=%s", t.TopicID, url.QueryEscape(t.TopicName))
		items = append(items, Item{Title: title, URL: link})
	}
	log.Printf("[tieba] 获取 %d 条", len(items))
	return items
}

// ── V2EX ─────────────────────────────────────────────────────────

func FetchV2EX() []Item {
	body, err := HTTPGet("https://www.v2ex.com", nil)
	if err != nil {
		log.Printf("[v2ex] 请求失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/v2ex/topics/hot")
	}
	re := regexp.MustCompile(`<span class="item_hot_topic_title">\s*<a href="([^"]+)"[^>]*>(.*?)</a>`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		log.Printf("[v2ex] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/v2ex/topics/hot")
	}
	items := make([]Item, 0, len(matches))
	for _, m := range matches {
		title := strings.TrimSpace(m[2])
		if title == "" {
			continue
		}
		items = append(items, Item{Title: title, URL: "https://www.v2ex.com" + m[1]})
	}
	log.Printf("[v2ex] 获取 %d 条", len(items))
	return items
}

// ── CSDN ─────────────────────────────────────────────────────────

func FetchCSDN() []Item {
	body, err := HTTPGet("https://blog.csdn.net/phoenix/web/blog/hotRank?&pageSize=30", nil)
	if err != nil {
		log.Printf("[csdn] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/csdn/hot")
	}
	var resp struct {
		Data []struct {
			Title    string `json:"articleTitle"`
			URL      string `json:"articleDetailUrl"`
			HotValue string `json:"pcHotRankScore"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data) == 0 {
		log.Printf("[csdn] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/csdn/hot")
	}
	items := make([]Item, 0, len(resp.Data))
	for _, d := range resp.Data {
		title := d.Title
		if d.HotValue != "" {
			title += "  🔥" + d.HotValue
		}
		items = append(items, Item{Title: title, URL: d.URL})
	}
	log.Printf("[csdn] 获取 %d 条", len(items))
	return items
}

// ── 豆瓣 ─────────────────────────────────────────────────────────

func FetchDouban() []Item {
	body, err := HTTPGet("https://m.douban.com/rexxar/api/v2/chart/hot_search_board?count=20&start=0", map[string]string{
		"Referer": "https://www.douban.com/gallery/",
	})
	if err != nil {
		log.Printf("[douban] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/douban/movie/playing")
	}
	var items []struct {
		Score float64 `json:"score"`
		Name  string  `json:"name"`
		URI   string  `json:"uri"`
	}
	if err := json.Unmarshal(body, &items); err != nil || len(items) == 0 {
		log.Printf("[douban] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/douban/movie/playing")
	}
	result := make([]Item, 0, len(items))
	for _, it := range items {
		link := it.URI
		if strings.HasPrefix(link, "douban://") {
			if u, err := url.Parse(link); err == nil {
				if q := u.Query().Get("q"); q != "" {
					link = "https://www.douban.com/search?q=" + url.QueryEscape(q)
				}
			}
		}
		if !strings.HasPrefix(link, "http") {
			link = "https://www.douban.com/search?q=" + url.QueryEscape(it.Name)
		}
		title := it.Name
		if it.Score > 0 {
			title += fmt.Sprintf("  🔥%.1f万", it.Score/10000)
		}
		result = append(result, Item{Title: title, URL: link})
	}
	log.Printf("[douban] 获取 %d 条", len(result))
	return result
}

// ── 搜狗 ─────────────────────────────────────────────────────────

func FetchSougou() []Item {
	body, err := HTTPGet("https://hotlist.imtt.qq.com/Fetch", nil)
	if err != nil {
		log.Printf("[sougou] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/sogou/hot")
	}
	var resp struct {
		Main []struct {
			Title string `json:"title"`
			URL   string `json:"url"`
			Score string `json:"score"`
		} `json:"main"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Main) == 0 {
		log.Printf("[sougou] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/sogou/hot")
	}
	items := make([]Item, 0, len(resp.Main))
	for _, m := range resp.Main {
		title := m.Title
		if m.Score != "" {
			title += "  🔥" + m.Score
		}
		items = append(items, Item{Title: title, URL: m.URL})
	}
	log.Printf("[sougou] 获取 %d 条", len(items))
	return items
}

// ── AcFun ─────────────────────────────────────────────────────────

func FetchAcfun() []Item {
	body, err := HTTPGet("https://www.acfun.cn/rest/pc-direct/rank/channel?channelId=&subChannelId=&rankLimit=30&rankPeriod=DAY", nil)
	if err != nil {
		log.Printf("[acfun] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/acfun/rank/all")
	}
	var resp struct {
		RankList []struct {
			Title string `json:"contentTitle"`
			URL   string `json:"shareUrl"`
		} `json:"rankList"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.RankList) == 0 {
		log.Printf("[acfun] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/acfun/rank/all")
	}
	items := make([]Item, 0, len(resp.RankList))
	for _, r := range resp.RankList {
		items = append(items, Item{Title: r.Title, URL: r.URL})
	}
	log.Printf("[acfun] 获取 %d 条", len(items))
	return items
}

// ── 虎扑 ─────────────────────────────────────────────────────────

func FetchHupu() []Item {
	body, err := HTTPGet("https://www.hupu.com/", nil)
	if err != nil {
		log.Printf("[hupu] 请求失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/hupu/hot")
	}
	re := regexp.MustCompile(`<a\s+href="([^"]+)"[^>]+>\s*<div[^>]+>\s*<div[^>]+>\d+</div>\s*<div[^>]+>(.*?)</div>`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		log.Printf("[hupu] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/hupu/hot")
	}
	items := make([]Item, 0, len(matches))
	for _, m := range matches {
		title := strings.TrimSpace(m[2])
		link := m[1]
		if title == "" {
			continue
		}
		if strings.HasPrefix(link, "/") {
			link = "https://www.hupu.com" + link
		}
		items = append(items, Item{Title: title, URL: link})
	}
	log.Printf("[hupu] 获取 %d 条", len(items))
	return items
}

// ── 夸克 ─────────────────────────────────────────────────────────

func FetchQuark() []Item {
	body, err := HTTPGet("https://biz.quark.cn/api/trending/ranking/getNewsRanking?modules=hotNews&uc_param_str=dnf", nil)
	if err != nil {
		log.Printf("[quark] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/quark/hot")
	}
	var resp struct {
		Data struct {
			HotNews struct {
				Item []struct {
					Title    string `json:"title"`
					URL      string `json:"url"`
					HotValue string `json:"hot"`
				} `json:"item"`
			} `json:"hotNews"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data.HotNews.Item) == 0 {
		log.Printf("[quark] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/quark/hot")
	}
	items := make([]Item, 0, len(resp.Data.HotNews.Item))
	for _, it := range resp.Data.HotNews.Item {
		title := it.Title
		if it.HotValue != "" {
			title += "  🔥" + it.HotValue
		}
		items = append(items, Item{Title: title, URL: it.URL})
	}
	log.Printf("[quark] 获取 %d 条", len(items))
	return items
}

// ── 36氪（RSS）────────────────────────────────────────────────────

func Fetch36KrDirect() []Item {
	body, err := HTTPGet("https://36kr.com/feed-newsflash", nil)
	if err != nil {
		log.Printf("[36kr] RSS 失败: %v，降级 vhan", err)
		return Fetch36Ke()
	}
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Channel struct {
			Items []struct {
				Title string `xml:"title"`
				Link  string `xml:"link"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(body, &rss); err != nil || len(rss.Channel.Items) == 0 {
		log.Printf("[36kr] 解析失败，降级 vhan")
		return Fetch36Ke()
	}
	items := make([]Item, 0, len(rss.Channel.Items))
	for _, it := range rss.Channel.Items {
		if it.Title != "" {
			items = append(items, Item{Title: it.Title, URL: it.Link})
		}
	}
	log.Printf("[36kr] RSS 获取 %d 条", len(items))
	return items
}

// ── CCTV新闻 ─────────────────────────────────────────────────────

func FetchCCTV() []Item {
	body, err := HTTPGet("https://news.cctv.com/2019/07/gaiban/cmsdatainterface/page/world_1.jsonp", nil)
	if err != nil {
		log.Printf("[cctv] API 失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/cctv/world")
	}
	s := strings.TrimSpace(string(body))
	// 去除 JSONP 包装 "data(" ... ")"
	if idx := strings.Index(s, "("); idx >= 0 {
		s = s[idx+1:]
	}
	if strings.HasSuffix(s, ")") {
		s = s[:len(s)-1]
	}
	var resp struct {
		Data struct {
			List []struct {
				Title string `json:"title"`
				URL   string `json:"url"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(s), &resp); err != nil || len(resp.Data.List) == 0 {
		log.Printf("[cctv] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/cctv/world")
	}
	items := make([]Item, 0, len(resp.Data.List))
	for _, it := range resp.Data.List {
		items = append(items, Item{Title: it.Title, URL: it.URL})
	}
	log.Printf("[cctv] 获取 %d 条", len(items))
	return items
}

// ── 人民网 ────────────────────────────────────────────────────────

func FetchRenmin() []Item {
	body, err := HTTPGet("http://www.people.com.cn/GB/59476/index.html", nil)
	if err != nil {
		log.Printf("[renmin] 请求失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/people/news")
	}
	sectionRe := regexp.MustCompile(`(?s)id="ta_1"[^>]*>(.*?)(?:</table>|id="ta_2")`)
	sectionMatch := sectionRe.FindStringSubmatch(string(body))
	if len(sectionMatch) < 2 {
		log.Printf("[renmin] 未找到要闻区域，降级 RSSHub")
		return ParseRSSWithFallback("/people/news")
	}
	linkRe := regexp.MustCompile(`(?s)<a\s+href="(http://[^"]+)"[^>]*>([^<]{3,})</a>`)
	matches := linkRe.FindAllStringSubmatch(sectionMatch[1], -1)
	items := make([]Item, 0, len(matches))
	for _, m := range matches {
		if m[1] == "http://www.people.com.cn/" {
			continue
		}
		items = append(items, Item{Title: strings.TrimSpace(m[2]), URL: m[1]})
	}
	log.Printf("[renmin] 获取 %d 条", len(items))
	return items
}

// ── 网易新闻 ─────────────────────────────────────────────────────

func FetchWangyiNews() []Item {
	body, err := HTTPGet("https://news.163.com/", nil)
	if err != nil {
		log.Printf("[wangyi] 请求失败: %v，降级 vhan", err)
		return FetchWYNews()
	}
	re := regexp.MustCompile(`<em>\d*</em>\s*<a href="([^"]+)"[^>]*>(.*?)</a>\s*<span>(\d*)</span>`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		log.Printf("[wangyi] 解析失败，降级 vhan")
		return FetchWYNews()
	}
	items := make([]Item, 0, len(matches))
	for _, m := range matches {
		title := strings.TrimSpace(m[2])
		if title == "" {
			continue
		}
		items = append(items, Item{Title: title, URL: m[1]})
	}
	log.Printf("[wangyi] 获取 %d 条", len(items))
	return items
}

// ── 搜狐新闻 ─────────────────────────────────────────────────────

func FetchSouhu() []Item {
	body, err := HTTPGet("https://www.sohu.com/", nil)
	if err != nil {
		log.Printf("[souhu] 请求失败: %v，降级 RSSHub", err)
		return ParseRSSWithFallback("/sohu/news")
	}
	re := regexp.MustCompile(`"title":"([^"]+)","url":"(https://www\.sohu\.com/a/[^"]+)"`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		log.Printf("[souhu] 解析失败，降级 RSSHub")
		return ParseRSSWithFallback("/sohu/news")
	}
	seen := make(map[string]bool)
	items := make([]Item, 0, 30)
	for _, m := range matches {
		title := strings.TrimSpace(m[1])
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		items = append(items, Item{Title: title, URL: m[2]})
		if len(items) >= 30 {
			break
		}
	}
	log.Printf("[souhu] 获取 %d 条", len(items))
	return items
}

// ── 澎湃新闻（直接 API，比 vhan 更稳定）─────────────────────────

func FetchPengPaiDirect() []Item {
	body, err := HTTPGet("https://www.thepaper.cn/load_index.jsp", map[string]string{
		"Referer": "https://www.thepaper.cn/",
	})
	if err != nil {
		log.Printf("[pengpai] 直接请求失败: %v，降级 vhan", err)
		return FetchPengPai()
	}
	re := regexp.MustCompile(`"name":"([^"]+)","contid":"(\d+)"`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		log.Printf("[pengpai] 解析失败，降级 vhan")
		return FetchPengPai()
	}
	seen := make(map[string]bool)
	items := make([]Item, 0, 20)
	for _, m := range matches {
		title := strings.TrimSpace(m[1])
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		items = append(items, Item{
			Title: title,
			URL:   "https://www.thepaper.cn/newsDetail_forward_" + m[2],
		})
		if len(items) >= 20 {
			break
		}
	}
	log.Printf("[pengpai] 获取 %d 条", len(items))
	return items
}

// ── 腾讯新闻（直接 API）─────────────────────────────────────────

func FetchQQNewsDirect() []Item {
	body, err := HTTPGet("https://r.inews.qq.com/gw/event/hot_ranking_list?page_size=30", map[string]string{
		"Referer": "https://news.qq.com/",
	})
	if err != nil {
		log.Printf("[qqnews] 直接 API 失败: %v，降级 vhan", err)
		return FetchQQNews()
	}
	var resp struct {
		Idlist []struct {
			Feeds []struct {
				Title string `json:"title"`
				URL   string `json:"url"`
			} `json:"feeds"`
		} `json:"idlist"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Idlist) == 0 {
		log.Printf("[qqnews] 解析失败，降级 vhan")
		return FetchQQNews()
	}
	items := make([]Item, 0, 30)
	for _, group := range resp.Idlist {
		for _, f := range group.Feeds {
			if f.Title != "" {
				items = append(items, Item{Title: f.Title, URL: f.URL})
			}
		}
	}
	log.Printf("[qqnews] 直接 API 获取 %d 条", len(items))
	return items
}

// ── 东球弟（体育）────────────────────────────────────────────────

func FetchDongqiudi() []Item {
	body, err := HTTPGet("https://www.dongqiudi.com/", nil)
	if err != nil {
		log.Printf("[dongqiudi] 请求失败: %v", err)
		return nil
	}
	re := regexp.MustCompile(`<a[^>]+href="(https://www\.dongqiudi\.com/articles/[^"]+)"[^>]*>\s*<h2[^>]*>([^<]+)</h2>`)
	matches := re.FindAllStringSubmatch(string(body), -1)
	seen := make(map[string]bool)
	items := make([]Item, 0, 20)
	for _, m := range matches {
		title := strings.TrimSpace(m[2])
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		items = append(items, Item{Title: title, URL: m[1]})
		if len(items) >= 20 {
			break
		}
	}
	log.Printf("[dongqiudi] 获取 %d 条", len(items))
	return items
}
