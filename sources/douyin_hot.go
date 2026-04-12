package sources

import (
	"encoding/json"
	"fmt"
	"log"
)

type vhanItem struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Hot   string `json:"hot"`
}

type vhanResp struct {
	Name string     `json:"name"`
	Data []vhanItem `json:"data"`
}

// fetchVhan 通用 vhan API 抓取
func fetchVhan(typeKey string) ([]vhanItem, error) {
	body, err := HTTPGet("https://hot-api.vhan.eu.org/v2?type="+typeKey, nil)
	if err != nil {
		return nil, err
	}
	var resp vhanResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("data 为空")
	}
	return resp.Data, nil
}

// makeVhanFetcher 生成一个 vhan source 的抓取函数
func makeVhanFetcher(typeKey string) func() []Item {
	return func() []Item {
		data, err := fetchVhan(typeKey)
		if err != nil {
			log.Printf("[%s] vhan 请求失败: %v", typeKey, err)
			return nil
		}
		items := make([]Item, 0, len(data))
		for _, d := range data {
			if d.Title == "" {
				continue
			}
			title := d.Title
			if d.Hot != "" {
				title += "  🔥" + d.Hot
			}
			items = append(items, Item{Title: title, URL: d.URL})
		}
		log.Printf("[%s] 获取 %d 条", typeKey, len(items))
		return items
	}
}

// 各平台抓取函数
var FetchDouyinHot = makeVhanFetcher("douyinHot")
var FetchPengPai = makeVhanFetcher("pengPai")
var FetchQQNews = makeVhanFetcher("qqNews")
var FetchWYNews = makeVhanFetcher("wyNews")
var FetchBaiduRD = makeVhanFetcher("baiduRD")
var FetchWBNews = makeVhanFetcher("wbNews")
var FetchHuXiu = makeVhanFetcher("huXiu")
var FetchGcores = makeVhanFetcher("gcores")
var FetchZhihuDay = makeVhanFetcher("zhihuDay")
var Fetch36Ke = makeVhanFetcher("36Ke")
var FetchITNews = makeVhanFetcher("itNews")
var FetchChongBluo = makeVhanFetcher("chongBluo")
var FetchWoShiPm = makeVhanFetcher("woShiPm")
