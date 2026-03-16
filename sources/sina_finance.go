package sources

import (
	"encoding/json"
	"fmt"
	"log"
)

// 涨幅榜 po=1（降序），跌幅榜 po=0（升序），各取 10 条
const sectorURLUp = "https://push2.eastmoney.com/api/qt/clist/get" +
	"?pn=1&pz=10&po=1&np=1&fltt=2&invt=2&fid=f3&fs=m:90+t:2&fields=f2,f3,f4,f12,f14"
const sectorURLDown = "https://push2.eastmoney.com/api/qt/clist/get" +
	"?pn=1&pz=10&po=0&np=1&fltt=2&invt=2&fid=f3&fs=m:90+t:2&fields=f2,f3,f4,f12,f14"

type sectorItem struct {
	F14 string  `json:"f14"` // 板块名
	F3  float64 `json:"f3"`  // 涨跌幅
	F12 string  `json:"f12"` // 代码
}

type sectorResp struct {
	Data struct {
		Diff []sectorItem `json:"diff"`
	} `json:"data"`
}

func fetchSectors(url string) []Item {
	body, err := HTTPGet(url, map[string]string{
		"Referer": "https://quote.eastmoney.com/",
	})
	if err != nil {
		return nil
	}
	var resp sectorResp
	if json.Unmarshal(body, &resp) != nil {
		return nil
	}
	items := make([]Item, 0, len(resp.Data.Diff))
	for _, s := range resp.Data.Diff {
		if s.F14 == "" {
			continue
		}
		sign := "+"
		if s.F3 < 0 {
			sign = ""
		}
		items = append(items, Item{
			Title: fmt.Sprintf("%s %s%.2f%%", s.F14, sign, s.F3),
			URL:   fmt.Sprintf("https://quote.eastmoney.com/center/boardlist.html#%s", s.F12),
		})
	}
	return items
}

// SectorData 涨跌榜数据，供 formatter 使用
type SectorData struct {
	Up   []Item
	Down []Item
}

// FetchSinaFinanceSectors 返回涨幅榜和跌幅榜（分开）
func FetchSinaFinanceSectors() SectorData {
	up := fetchSectors(sectorURLUp)
	down := fetchSectors(sectorURLDown)
	if len(up) == 0 && len(down) == 0 {
		log.Println("[sina_finance] 板块数据抓取失败")
	}
	return SectorData{Up: up, Down: down}
}

// FetchSinaFinance 实现 FetchFunc 接口，返回合并列表（供去重/推送用）
// 实际格式化由 formatter 特殊处理
func FetchSinaFinance() []Item {
	data := FetchSinaFinanceSectors()
	// 合并：涨幅在前，跌幅在后，用特殊前缀区分
	all := make([]Item, 0, len(data.Up)+len(data.Down))
	for _, item := range data.Up {
		all = append(all, Item{Title: "UP:" + item.Title, URL: item.URL})
	}
	for _, item := range data.Down {
		all = append(all, Item{Title: "DOWN:" + item.Title, URL: item.URL})
	}
	return all
}
