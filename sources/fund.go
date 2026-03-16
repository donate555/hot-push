package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// FundData 单只基金实时数据
type FundData struct {
	Code          string
	Name          string
	NetValue      string
	ChangePercent string
	ChangeAmount  string
	IsUp          bool
}

// FetchFund 批量查询基金实时估值（天天基金接口）
// codes: 基金代码列表，如 ["110011", "000001"]
func FetchFund(codes []string) []FundData {
	if len(codes) == 0 {
		return nil
	}
	// 天天基金批量估值接口
	url := fmt.Sprintf(
		"https://fundmobapi.eastmoney.com/FundMNewApi/FundMNFInfo?pageIndex=1&pageSize=50&plat=Android&appType=ttjj&product=EFund&Version=1&deviceid=x&Fcodes=%s",
		strings.Join(codes, "%2C"),
	)
	body, err := HTTPGet(url, map[string]string{
		"Referer": "https://fund.eastmoney.com/",
	})
	if err != nil {
		log.Printf("[fund] 接口请求失败: %v", err)
		return fetchFundFallback(codes)
	}

	var resp struct {
		Datas []struct {
			FCODE     string  `json:"FCODE"`
			SHORTNAME string  `json:"SHORTNAME"`
			NAV       string  `json:"NAV"`       // 最新净值
			NAVCHGRT  string  `json:"NAVCHGRT"`  // 净值涨跌幅%
			GSZ       *string `json:"GSZ"`       // 今日估值（交易时间有值）
			GSZZL     *string `json:"GSZZL"`     // 估算涨跌幅%（交易时间有值）
		} `json:"Datas"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Datas) == 0 {
		log.Printf("[fund] 解析失败，降级: %v", err)
		return fetchFundFallback(codes)
	}

	result := make([]FundData, 0, len(resp.Datas))
	for _, d := range resp.Datas {
		// 优先用实时估值，非交易时间用昨日净值涨跌幅
		pct := d.NAVCHGRT
		netVal := d.NAV
		if d.GSZZL != nil && *d.GSZZL != "" {
			pct = *d.GSZZL
		}
		if d.GSZ != nil && *d.GSZ != "" {
			netVal = *d.GSZ
		}
		isUp := !strings.HasPrefix(pct, "-")
		sign := ""
		if isUp && pct != "" && pct != "0.00" {
			sign = "+"
		}
		result = append(result, FundData{
			Code:          d.FCODE,
			Name:          d.SHORTNAME,
			NetValue:      netVal,
			ChangePercent: sign + pct + "%",
			ChangeAmount:  "",
			IsUp:          isUp,
		})
	}
	return result
}

// fetchFundFallback 降级：逐个查询天天基金单只接口
func fetchFundFallback(codes []string) []FundData {
	result := make([]FundData, 0, len(codes))
	for _, code := range codes {
		url := fmt.Sprintf("https://fundgz.1234567.com.cn/js/%s.js?rt=1463558676006", code)
		body, err := HTTPGet(url, map[string]string{
			"Referer": "https://fund.eastmoney.com/",
		})
		if err != nil {
			log.Printf("[fund] %s 查询失败: %v", code, err)
			continue
		}
		// 返回格式: jsonpgz({"fundcode":"110011","name":"易方达中小盘","jzrq":"2026-03-15","dwjz":"3.1230","gsz":"3.1500","gszzl":"0.86","gztime":"2026-03-16 15:00"});
		s := string(body)
		s = strings.TrimPrefix(s, "jsonpgz(")
		s = strings.TrimSuffix(strings.TrimSpace(s), ");")
		var d struct {
			Fundcode string `json:"fundcode"`
			Name     string `json:"name"`
			Dwjz     string `json:"dwjz"`  // 昨日净值
			Gsz      string `json:"gsz"`   // 今日估值
			Gszzl    string `json:"gszzl"` // 估算涨跌幅
			Gztime   string `json:"gztime"`
		}
		if json.Unmarshal([]byte(s), &d) != nil {
			continue
		}
		pct := d.Gszzl
		isUp := !strings.HasPrefix(pct, "-")
		sign := ""
		if isUp && pct != "" && pct != "0.00" {
			sign = "+"
		}
		result = append(result, FundData{
			Code:          d.Fundcode,
			Name:          d.Name,
			NetValue:      d.Gsz,
			ChangePercent: sign + pct + "%",
			ChangeAmount:  "",
			IsUp:          isUp,
		})
	}
	return result
}
