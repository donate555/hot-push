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
	"baidu_hot":       FetchBaiduHot,
	"twitter_trending": FetchTwitterTrending,
	"google_trending":  FetchGoogleTrending,
	"toutiao_hot":      FetchToutiaoHot,
	"douyin_hot":       FetchDouyinHot,
	"pengpai":          FetchPengPai,
	"qq_news":          FetchQQNews,
	"wy_news":          FetchWYNews,
	"baidu_rd":         FetchBaiduRD,
	"wb_news":          FetchWBNews,
	"huxiu":            FetchHuXiu,
	"gcores":           FetchGcores,
	"zhihu_day":        FetchZhihuDay,
	"36ke":             Fetch36Ke,
	"it_news":          FetchITNews,
	"chongbluo":        FetchChongBluo,
	"woshipm":          FetchWoShiPm,
}
