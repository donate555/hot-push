# HotPush

热榜聚合推送服务，并发抓取 30+ 平台热点内容，定时推送到享脉（Sharexm）企业版。

## 功能

- **30+ 数据源**：国内热榜 + 国际新闻，全部并发抓取，等待完成后一次性推送
- **聚合推送**：相同推送目标的榜单自动合并成一条消息
- **国际新闻**：美联社、俄塔社、Fox News、全球新闻、联合早报，英文标题自动翻译
- **个人专属**：基金实时估值 + 股票板块涨跌榜合并推送
- **翻译**：百度翻译，批量翻译失败时自动降级逐条翻译，遇到敏感词跳过
- **降级机制**：每个数据源都有备用方案（vhan API / RSSHub）
- **配置热重载**：修改 `config.json` 后 500ms 内自动生效，无需重启
- **HTTP 接口**：手动触发推送、重载配置
- **测试模式**：`--test` 每个平台只取 3 条，快速验证所有平台

## 快速开始

```bash
cp config.example.json config.json
# 编辑 config.json 填入配置
go run . --now          # 立即推送一次
go run . --test         # 测试模式（每平台3条）
go run .                # 启动定时服务
```

### Docker 部署

```bash
docker build -t hotpush .
docker run -d \
  -p 8080:8080 \
  -v /your/path/config.json:/app/config.json \
  --name hotpush \
  hotpush
```

> Docker 内配置热重载依赖文件监听，如不生效可调用 `/reload` 接口手动重载。

## 命令行参数

| 参数 | 说明 |
|---|---|
| `--config` | 配置文件路径（默认 `config.json`） |
| `--port` | HTTP 监听端口（默认 `8080`，`0` 不启动） |
| `--now` | 立即推送所有启用平台后退出 |
| `--source` | 指定平台，逗号分隔，如 `baidu_hot,zhihu` |
| `--fund` | 立即推送基金+股票后退出 |
| `--test` | 测试模式：每平台只取 3 条，推送所有启用平台 |

## HTTP 接口

| 接口 | 说明 |
|---|---|
| `GET /push` | 立即触发全量推送（异步） |
| `GET /reload` | 手动重载配置并重建定时任务 |
| `GET /health` | 健康检查 |

## 配置说明

参考 `config.example.json`。

### 全局字段

| 字段 | 说明 |
|---|---|
| `sharexm_host` | 享脉 API 地址 |
| `sharexm_secret` | 享脉 Secret |
| `baidu_translate_appid` | 百度翻译 AppID |
| `baidu_translate_secret` | 百度翻译 Secret |
| `zhihu_cookie` | 知乎登录 Cookie |
| `weibo_cookie` | 微博登录 Cookie |
| `twitterapi_io_key` | twitterapi.io API Key（Twitter 热搜，可选） |
| `proxy` | HTTP 代理，如 `http://127.0.0.1:7890`（访问 Google/国际 RSS 时使用） |
| `dedup_file` | 去重缓存文件，默认 `sent_items.json` |
| `rsshub_hosts` | RSSHub 实例列表，按顺序降级 |

### sources 数据源配置

```json
"baidu_hot": {
  "webhooks": ["webhook_id"],    // 群 webhook ID 列表（空数组则不推群）
  "users":    ["user_id"],       // 个人用户 ID 列表
  "times":    ["08:00","12:00"], // 每日推送时间点
  "max_items": 30,               // 最多推送条数，0 不限
  "enabled":  true
}
```

**同一时间点、相同 webhooks+users 的数据源会自动合并成一条推送。**

国际新闻（`intl_news`）始终单独推送，不与国内榜单合并。

### 支持的数据源

**国内热榜**

| ID | 平台 | 主数据源 | 降级方案 |
|---|---|---|---|
| `weibo` | 微博热搜 | 微博 API | RSSHub |
| `zhihu` | 知乎热榜 | 知乎 API | RSSHub |
| `bilibili` | B站热搜 | B站 API | RSSHub |
| `baidu_hot` | 百度热搜 | 百度 API | RSSHub |
| `toutiao_hot` | 今日头条 | 头条 API | RSSHub |
| `douyin_hot` | 抖音热榜 | 抖音 API | vhan |
| `sina_news` | 新浪财经头条 | 新浪 API | — |
| `qq_news` | 腾讯新闻 | 腾讯 API | vhan |
| `wy_news` | 网易新闻 | 网易页面 | vhan |
| `pengpai` | 澎湃新闻 | 澎湃页面 | vhan |
| `huxiu` | 虎嗅 | vhan | — |
| `gcores` | 机核 | vhan | — |
| `zhihu_day` | 知乎日报 | vhan | — |
| `36ke` | 36氪 | RSS | vhan |
| `it_news` | IT之家 | vhan | — |
| `chongbluo` | 虫部落 | vhan | — |
| `woshipm` | 人人都是产品经理 | vhan | — |
| `tieba` | 百度贴吧 | 贴吧 API | RSSHub |
| `v2ex` | V2EX | 页面解析 | RSSHub |
| `csdn` | CSDN | CSDN API | RSSHub |
| `douban` | 豆瓣热搜 | 豆瓣 API | RSSHub |
| `sougou` | 搜狗热搜 | 搜狗 API | RSSHub |
| `acfun` | AcFun | AcFun API | RSSHub |
| `hupu` | 虎扑 | 页面解析 | RSSHub |
| `quark` | 夸克热搜 | 夸克 API | — |
| `cctv` | CCTV新闻 | CCTV JSONP | RSSHub |
| `renmin` | 人民网 | 页面解析 | RSSHub |
| `souhu` | 搜狐新闻 | 页面解析 | RSSHub |
| `dongqiudi` | 懂球帝 | 页面解析 | — |
| `baidu_rd` | 百度热点 | vhan | — |
| `wb_news` | 微博要闻 | vhan | — |
| `github_trending` | GitHub Trending | OSSInsight API | GitHub Search API |
| `twitter_trending` | Twitter 热搜（美国） | twitterapi.io | getdaytrends.com |
| `google_trending` | 谷歌热搜 | Google Trends RSS | — |
| `sina_finance` | 股票板块涨跌榜 | 东方财富 API | — |

**国际新闻**（`intl_news`，单独推送，英文自动翻译）

| 来源 | RSS 地址 |
|---|---|
| 美联社 | RSSHub /apnews |
| 俄塔社 | tass.com/rss/v2.xml |
| Fox News | moxie.foxnews.com |
| 全球新闻 | globalnews.ca/feed |
| 联合早报 | zaobao.com.sg/rss/china（中文，无需翻译） |

### fund_users 基金+股票配置

```json
{
  "user_id": "211093",
  "funds": ["002611", "004224"],
  "times": ["09:30", "11:30", "15:00"],
  "include_finance": true,   // 同时推送股票板块涨跌榜
  "enabled": true
}
```

基金和股票涨跌榜合并成一条推送，只发给个人，不推群。

## 项目结构

```
hotpush-go/
├── main.go                  # 主程序：并发抓取、聚合推送、定时任务、HTTP
├── config.json              # 运行配置（不入库）
├── config.example.json      # 配置示例
├── Dockerfile
├── config/
│   └── config.go            # 配置结构与加载
├── sources/
│   ├── base.go              # HTTP 工具、RSS 解析
│   ├── registry.go          # 数据源注册表
│   ├── weibo.go / zhihu.go / bilibili.go
│   ├── baidu_hot.go         # 百度热搜
│   ├── toutiao_hot.go       # 今日头条
│   ├── douyin_hot.go        # 抖音 + vhan 通用抓取
│   ├── extra_sources.go     # 贴吧、V2EX、CSDN、豆瓣等
│   ├── intl_news.go         # 国际新闻（并发 RSS + 翻译）
│   ├── twitter_trending.go  # Twitter 热搜
│   ├── google_trending.go   # 谷歌热搜
│   ├── sina_finance.go      # 股票板块涨跌榜
│   ├── sina_news.go         # 新浪财经头条
│   ├── github_trending.go   # GitHub Trending
│   └── fund.go              # 基金实时估值
├── pusher/
│   └── pusher.go            # 享脉推送（群 webhook + 个人）
├── formatter/
│   └── formatter.go         # Markdown 格式化
├── translator/
│   └── translator.go        # 百度翻译（批量 + 逐条降级）
└── dedup/
    └── dedup.go             # 去重缓存
```
