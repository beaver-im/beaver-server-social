# 构建阶段：只负责把二进制编出来，镜像 tag 为 beaver_server_social
# 运行镜像见 deploy/Dockerfile（FROM beaver_server_social，按 BIN 取单个二进制）
FROM golang:alpine AS builder
LABEL stage=gobuilder

ENV CGO_ENABLED=0
ENV GOPROXY=https://goproxy.cn,direct

RUN apk add --no-cache tzdata

WORKDIR /build

COPY go.mod .
COPY go.sum .

COPY . .
RUN go mod tidy

# ==================== SOCIAL 相关服务 ====================
# social_api（社交服务，22100）
RUN go build -ldflags="-s -w" -o social_api/social app/social/social_api/social.go
