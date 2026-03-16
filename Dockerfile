# ── 构建阶段 ──────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o hotpush .

# ── 运行阶段 ──────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/hotpush .

# config.json 通过挂载卷传入，使用前需挂载宿主机配置文件
VOLUME ["/app/config.json"]

EXPOSE 8080

ENTRYPOINT ["./hotpush", "--port", "8080"]
