#!/bin/sh
set -e

echo "[entrypoint] DOMAIN=${DOMAIN:-<empty>} SSL_CERT_PATH=${SSL_CERT_PATH}"

TEMPLATE=/etc/nginx/conf.d/nginx-http.conf.template

if [ -n "${SSL_CERT_PATH}" ] && [ -n "${SSL_KEY_PATH}" ] && \
   [ -f "${SSL_CERT_PATH}" ] && [ -f "${SSL_KEY_PATH}" ]; then
  echo "[entrypoint] TLS 证书就绪，启用 HTTPS（80 + 443）"
  TEMPLATE=/etc/nginx/conf.d/nginx-https.conf.template
else
  echo "[entrypoint] TLS 证书缺失，降级为仅 80 服务"
fi

# 移除镜像自带的 default.conf，避免 80 端口重复监听
rm -f /etc/nginx/conf.d/default.conf

# envsubst 仅替换模板变量，nginx 运行时变量($host/$request_uri 等)原样保留
envsubst '${DOMAIN} ${SSL_CERT_PATH} ${SSL_KEY_PATH}' < "${TEMPLATE}" > /etc/nginx/conf.d/default.conf

exec nginx -g 'daemon off;'
