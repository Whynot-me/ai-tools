#!/bin/bash
# 一键启动 AI Daily 全栈应用
# 后端 + 前端 + 数据库

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 颜色
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

PID_DIR="$SCRIPT_DIR/.runtime"
mkdir -p "$PID_DIR"

# 加载 .env
if [ -f "backend/.env" ]; then
    set -a
    source <(sed 's/=\(.*\)/="\1"/' backend/.env | grep -v '^#')
    set +a
fi

# 从 .env 获取后端监听地址（默认 :8080）
BACKEND_ADDR="http://localhost${LISTEN_ADDR:-:8080}"
BACKEND_PORT="${LISTEN_ADDR#:}"
BACKEND_PORT="${BACKEND_PORT:-8080}"

# 清理函数
cleanup() {
    echo -e "\n${YELLOW}正在关闭服务...${NC}"
    [ -f "$PID_DIR/backend.pid" ] && kill "$(cat "$PID_DIR/backend.pid")" 2>/dev/null || true
    [ -f "$PID_DIR/frontend.pid" ] && kill "$(cat "$PID_DIR/frontend.pid")" 2>/dev/null || true
    rm -f "$PID_DIR"/*.pid
    echo -e "${GREEN}✓ 服务已停止${NC}"
}

trap cleanup EXIT INT TERM

# 1. 数据库
echo -e "${BLUE}[1/3]${NC} 启动 PostgreSQL..."
if ! docker ps --filter name=ainews-postgres --format "{{.Names}}" | grep -q ainews-postgres; then
    if docker ps -a --filter name=ainews-postgres --format "{{.Names}}" | grep -q ainews-postgres; then
        docker start ainews-postgres
    else
        echo -e "    ${RED}✗ 容器 ainews-postgres 不存在，请先创建${NC}"
        echo "    参考命令：docker run -d --name ainews-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=ainews -p 5432:5432 postgres:15"
        exit 1
    fi
fi
echo -e "    ${GREEN}✓ PostgreSQL 运行中${NC}"

# 2. 后端
echo -e "${BLUE}[2/3]${NC} 启动后端服务..."
cd "$SCRIPT_DIR/backend"
ADMIN_TOKEN=${ADMIN_TOKEN:-dev-token} \
    go run ./cmd/server/ \
    > "$PID_DIR/backend.log" 2>&1 &
echo $! > "$PID_DIR/backend.pid"
cd "$SCRIPT_DIR"

# 等待后端就绪
for i in {1..20}; do
    if curl -s $BACKEND_ADDR/healthz > /dev/null 2>&1; then
        break
    fi
    sleep 1
done

if ! curl -s $BACKEND_ADDR/healthz > /dev/null 2>&1; then
    echo -e "    ${RED}✗ 后端启动失败，请查看 $PID_DIR/backend.log${NC}"
    exit 1
fi
echo -e "    ${GREEN}✓ 后端服务运行中 (:$BACKEND_PORT)${NC}"

# 检查简报是否启用（.env 中 LLM_API_KEY 非空时）
BRIEF_STATUS="unknown"
if command -v python3 &> /dev/null; then
  BRIEF_STATUS=$(curl -s $BACKEND_ADDR/ready 2>&1 | python3 -c "import sys,json; d=json.load(sys.stdin); print('enabled' if d.get('brief',{}).get('enabled') else 'disabled')" 2>/dev/null || echo "unknown")
fi
echo -e "    ${GREEN}  brief: $BRIEF_STATUS${NC}"

# 3. 前端
echo -e "${BLUE}[3/3]${NC} 启动前端服务..."
cd "$SCRIPT_DIR/frontend"
NUXT_PUBLIC_USE_MOCK=false NUXT_PUBLIC_API_BASE="$BACKEND_ADDR" npx nuxt dev \
    > "$PID_DIR/frontend.log" 2>&1 &
echo $! > "$PID_DIR/frontend.pid"
cd "$SCRIPT_DIR"

# 等待前端就绪
for i in {1..30}; do
    if curl -s http://localhost:3000 > /dev/null 2>&1 || curl -s http://localhost:3002 > /dev/null 2>&1; then
        break
    fi
    sleep 1
done

# 检测实际端口
FRONTEND_PORT=3000
if curl -s http://localhost:3002 > /dev/null 2>&1 && ! curl -s http://localhost:3000 > /dev/null 2>&1; then
    FRONTEND_PORT=3002
fi
echo -e "    ${GREEN}✓ 前端服务运行中 (:$FRONTEND_PORT)${NC}"

# 完成
echo ""
echo -e "${GREEN}═══════════════════════════════════════${NC}"
echo -e "${GREEN}  AI Daily 全栈服务已启动${NC}"
echo -e "${GREEN}═══════════════════════════════════════${NC}"
echo ""
echo -e "  ${BLUE}前端:${NC} http://localhost:$FRONTEND_PORT"
echo -e "  ${BLUE}后端:${NC} $BACKEND_ADDR"
echo -e "  ${BLUE}日志:${NC}"
echo "    后端: tail -f $PID_DIR/backend.log"
echo "    前端: tail -f $PID_DIR/frontend.log"
echo ""
echo -e "  ${YELLOW}按 Ctrl+C 停止所有服务${NC}"
echo ""

# 保持前台（等待子进程）
wait
