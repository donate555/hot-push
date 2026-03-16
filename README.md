# HotPush

热榜聚合推送服务，自动抓取多平台热点内容，定时推送到享脉（Sharexm）企业版。

## 功能

- 支持 6 个数据源：微博热搜、知乎热榜、B站热搜、新浪财经头条、股票板块涨跌榜、GitHub Trending
- 个人基金涨跌推送（天天基金实时估值）
- 每个数据源独立配置推送目标、时间点、数量限制
- GitHub Trending 描述自动翻译为中文（百度翻译）
- 去重机制，避免重复推送
- HTTP 接口手动触发全量推送
- 配置文件热重载，修改后无需重启
- 支持 Docker 部署

## 快速开始

### 本地运行

**1. 复制配置文件**

```bash
cp config.example.json config.json
```

**2. 编辑 `config.json`，填入真实配置**（见下方配置说明）

**3. 编译运行**

```bash
go build -o hotpush .
./hotpush
```

### Docker 部署

**1. 构建镜像**

```bash
docker build -t hotpush .
```

**2. 运行容器**

```bash
docker run -d \
  -p 8080:8080 \
  -v /your/path/config.json:/app/config.json \
  --name hotpush \
  hotpush
```

容器启动后会立即推送一次，并按配置的时间点自动定时推送。

## 配置说明

配置文件为 `config.json`，参考 `config.example.json`。

| 字段 | 说明 |
|---|---|
| `sharexm_host` | 享脉 API 地址 |
| `sharexm_secret` | 享脉 Secret |
| `baidu_translate_appid` | 百度翻译 AppID（用于翻译 GitHub 描述） |
| `baidu_translate_secret` | 百度翻译 Secret |
| `zhihu_cookie` | 知乎登录 Cookie |
| `weibo_cookie` | 微博登录 Cookie |
| `dedup_file` | 去重缓存文件路径，默认 `sent_items.json` |
| `sources` | 各数据源推送配置 |
| `fund_users` | 基金个人推送配置 |

### sources 数据源配置

每个数据源支持以下字段：

```json
"weibo": {
  "webhooks": ["webhook_id"],   // 推送的群 webhook ID 列表
  "users":    ["user_id"],      // 推送的个人用户 ID 列表
  "times":    ["08:00","18:00"],// 每日推送时间点
  "max_items": 30,              // 最多推送条数，0 表示不限
  "enabled":  true              // 是否启用
}
```

可用数据源 ID：`weibo` / `zhihu` / `bilibili` / `sina_finance` / `sina_news` / `github_trending`

### fund_users 基金配置

```json
{
  "user_id": "your_user_id",          // 享脉用户 ID
  "funds":   ["000001", "110011"],    // 基金代码列表
  "times":   ["09:30", "11:30", "15:00"],
  "enabled": true
}
```

基金只推送给个人，不推群。

## HTTP 接口

| 接口 | 说明 |
|---|---|
| `GET /push` | 立即触发全量推送（异步，立即返回） |
| `GET /health` | 健康检查 |

```bash
# 手动触发推送
curl http://localhost:8080/push

# 健康检查
curl http://localhost:8080/health
```

## 命令行参数

```
--config  配置文件路径（默认 config.json）
--port    HTTP 监听端口（默认 8080，设为 0 不启动 HTTP）
--now     立即推送所有启用的数据源后退出
--source  指定数据源，逗号分隔，如 weibo,zhihu
--fund    立即推送所有用户基金后退出
```

## 配置热重载

修改宿主机上的 `config.json` 后，服务会在 500ms 内自动重新加载配置并重建定时任务，无需重启容器。

## 项目结构

```
hotpush-go/
├── main.go                 # 主程序，定时任务、HTTP 服务、热重载
├── config.json             # 运行配置（不入库）
├── config.example.json     # 配置示例
├── Dockerfile
├── config/
│   └── config.go           # 配置加载
├── sources/
│   ├── base.go             # HTTP 工具、RSS 解析
│   ├── weibo.go
│   ├── zhihu.go
│   ├── bilibili.go
│   ├── sina_finance.go     # 股票板块涨跌榜
│   ├── sina_news.go        # 财经头条
│   ├── github_trending.go  # GitHub Trending（OSSInsight）
│   ├── fund.go             # 基金实时估值
│   └── registry.go         # 数据源注册表
├── pusher/
│   └── pusher.go           # 享脉推送
├── formatter/
│   └── formatter.go        # Markdown 格式化
├── dedup/
│   └── dedup.go            # 去重
└── translator/
    └── translator.go       # 百度翻译
```
