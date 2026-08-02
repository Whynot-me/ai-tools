# syntax=docker/dockerfile:1

# ===== 构建阶段 =====
FROM node:22-alpine AS builder

# 国内服务器直连 registry.npmjs.org 不稳，默认走 npmmirror 镜像；可用 --build-arg NPM_REGISTRY=... 覆盖
ARG NPM_REGISTRY=https://registry.npmmirror.com
ENV npm_config_registry=$NPM_REGISTRY

WORKDIR /app

# 依赖分层缓存
COPY package.json package-lock.json ./
RUN npm ci

# 复制源码并构建（.dockerignore 已排除 node_modules/.output/.nuxt 等）
COPY . .

# runtimeConfig.public 在构建期内联进客户端 bundle：NUXT_PUBLIC_* 必须以 build-time ARG 固定
ARG NUXT_PUBLIC_API_BASE=
ARG NUXT_PUBLIC_USE_MOCK=false
ENV NUXT_PUBLIC_API_BASE=$NUXT_PUBLIC_API_BASE \
    NUXT_PUBLIC_USE_MOCK=$NUXT_PUBLIC_USE_MOCK

RUN npm run build

# ===== 运行阶段 =====
FROM node:22-alpine

WORKDIR /app

ENV NODE_ENV=production \
    HOST=0.0.0.0 \
    PORT=3000 \
    NITRO_HOST=0.0.0.0 \
    NITRO_PORT=3000

COPY --from=builder /app/.output ./.output

EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
