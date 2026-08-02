# syntax=docker/dockerfile:1

# ===== 构建阶段 =====
FROM golang:1.25-alpine AS builder

# 国内服务器直连 proxy.golang.org 超时，默认走 goproxy.cn 镜像；可用 --build-arg GOPROXY=... 覆盖
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=$GOPROXY

WORKDIR /app

# 先复制依赖清单，利用 Docker 分层缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制全部源码并编译（.dockerignore 已排除 .env/测试/日志）
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server

# ===== 运行阶段 =====
FROM alpine:3.20

# tzdata：TIMEZONE(Asia/Shanghai) 时区计算；ca-certificates：采集器/LLM HTTPS 访问
RUN apk add --no-cache tzdata ca-certificates

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/server /app/server

EXPOSE 8088

ENTRYPOINT ["/app/server"]
