package formatter

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"hotpush-go/sources"
)

var reSpaces = regexp.MustCompile(`\s+`)

func cleanTitle(title string) string {
	title = strings.ReplaceAll(title, "|", "｜")
	return strings.TrimSpace(reSpaces.ReplaceAllString(title, " "))
}

func cleanURL(u string) string {
	return strings.ReplaceAll(u, " ", "%20")
}

// FormatSource 格式化单个平台热榜，sina_finance 用表格，其余用列表
func FormatSource(sourceID, sourceName string, items []sources.Item) string {
	if len(items) == 0 {
		return ""
	}
	if sourceID == "sina_finance" {
		return formatFinanceTable(sourceName, items)
	}
	return formatList(sourceName, items)
}

func formatList(sourceName string, items []sources.Item) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("### 🔥 %s\n", sourceName))
	for i, item := range items {
		title := cleanTitle(item.Title)
		u := cleanURL(item.URL)
		if u != "" {
			sb.WriteString(fmt.Sprintf("%d. [%s](%s)\n", i+1, title, u))
		} else {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, title))
		}
	}
	return sb.String()
}

// formatFinanceTable 涨跌榜表格：左列涨红色，右列跌绿色
// items 中涨幅条目以 "UP:" 开头，跌幅以 "DOWN:" 开头
func formatFinanceTable(sourceName string, items []sources.Item) string {
	now := time.Now().Format("15:04")
	var up, down []sources.Item
	for _, item := range items {
		if strings.HasPrefix(item.Title, "UP:") {
			up = append(up, sources.Item{Title: item.Title[3:], URL: item.URL})
		} else if strings.HasPrefix(item.Title, "DOWN:") {
			down = append(down, sources.Item{Title: item.Title[5:], URL: item.URL})
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("### 📊 %s  %s\n", sourceName, now))
	sb.WriteString("| 涨幅板块 | 涨幅 | 跌幅板块 | 跌幅 |\n")
	sb.WriteString("|:--|--:|:--|--:|\n")

	rows := len(up)
	if len(down) > rows {
		rows = len(down)
	}
	for i := 0; i < rows; i++ {
		upName, upPct, upURL := "", "", ""
		downName, downPct, downURL := "", "", ""
		if i < len(up) {
			upName, upPct = splitNamePct(up[i].Title)
			upURL = cleanURL(up[i].URL)
		}
		if i < len(down) {
			downName, downPct = splitNamePct(down[i].Title)
			downURL = cleanURL(down[i].URL)
		}
		upCell := colorCell(upName, upURL, "red")
		upPctCell := fmt.Sprintf("<font color=\"red\">%s</font>", upPct)
		downCell := colorCell(downName, downURL, "green")
		downPctCell := fmt.Sprintf("<font color=\"green\">%s</font>", downPct)
		if upName == "" {
			upCell, upPctCell = "", ""
		}
		if downName == "" {
			downCell, downPctCell = "", ""
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", upCell, upPctCell, downCell, downPctCell))
	}
	return sb.String()
}

// colorCell 生成带颜色的链接或文字单元格
func colorCell(name, url, color string) string {
	if name == "" {
		return ""
	}
	colored := fmt.Sprintf("<font color=\"%s\">%s</font>", color, name)
	if url != "" {
		return fmt.Sprintf("[%s](%s)", colored, url)
	}
	return colored
}

// splitNamePct 从 "板块名 +X.XX%" 拆出名称和涨跌幅
func splitNamePct(title string) (name, pct string) {
	parts := strings.Fields(title)
	if len(parts) >= 2 {
		return strings.Join(parts[:len(parts)-1], " "), parts[len(parts)-1]
	}
	return title, ""
}

// FormatFund 格式化基金涨跌推送（个人专属）
func FormatFund(items []FundItem) string {
	if len(items) == 0 {
		return ""
	}
	now := time.Now().Format("15:04")
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("### 💰 我的基金  %s\n", now))
	sb.WriteString("| 基金 | 净值 | 涨跌幅 |\n")
	sb.WriteString("|:--|--:|--:|\n")
	for _, f := range items {
		color := "green"
		if f.IsUp {
			color = "red"
		}
		pct := fmt.Sprintf("<font color=\"%s\">%s</font>", color, f.ChangePercent)
		name := f.Name
		if f.Code != "" {
			name = fmt.Sprintf("[%s](https://fund.eastmoney.com/%s.html)", f.Name, f.Code)
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s |\n", name, f.NetValue, pct))
	}
	return sb.String()
}

// FundItem 单只基金数据
type FundItem struct {
	Code          string
	Name          string
	NetValue      string // 最新净值
	ChangePercent string // 涨跌幅 如 +1.23%
	ChangeAmount  string // 涨跌额 如 +0.0123
	IsUp          bool
}
