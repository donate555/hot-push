package sources

// FetchFunc 抓取函数类型
type FetchFunc func() []Item

// SourceMap 所有数据源注册表
var SourceMap = map[string]FetchFunc{
	"weibo":           FetchWeibo,
	"zhihu":           FetchZhihu,
	"bilibili":        FetchBilibili,
	"sina_finance":    FetchSinaFinance,
	"sina_news":       FetchSinaNews,
	"github_trending": FetchGithubTrending,
}
