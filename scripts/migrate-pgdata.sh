#!/usr/bin/env bash
set -euo pipefail

# 迁移 compose 托管 postgres：pg_dump 导出旧容器 → 备份 → 导入新库
# 用法: ./scripts/migrate-pgdata.sh <源容器名> [目标compose服务名] [--force]
# 示例: ./scripts/migrate-pgdata.sh ainews-postgres postgres

SRC_CONTAINER="${1:?用法: $0 <源容器名> [目标compose服务名] [--force]}"
COMPOSE_SERVICE="${2:-postgres}"
FORCE="${3:-}"

DB_NAME=ainews
BACKUP_DIR=.runtime/migration-backups
TIMESTAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP_FILE="${BACKUP_DIR}/migration-backup-${TIMESTAMP}.dump.gz"

# GORM 实际表名（非 source_results）
TABLES=(articles projects collection_runs collection_source_results briefs)

log() { echo "[migrate] $*"; }

# 1. 校验源容器运行中
if ! docker ps --format '{{.Names}}' | grep -qx "${SRC_CONTAINER}"; then
  echo "错误: 源容器 ${SRC_CONTAINER} 未运行。请先 docker start ${SRC_CONTAINER}" >&2
  exit 1
fi
log "源容器 ${SRC_CONTAINER} 运行中"

# 2. 启动 compose（backend AutoMigrate 建表）并等待 postgres 健康
log "启动 compose 服务并等待 postgres 健康..."
docker compose up -d --build >/dev/null
for i in $(seq 1 60); do
  if docker compose exec -T "${COMPOSE_SERVICE}" pg_isready -U postgres -d "${DB_NAME}" >/dev/null 2>&1; then
    log "postgres 就绪"
    break
  fi
  [ "$i" -eq 60 ] && { echo "错误: postgres 60 秒内未就绪" >&2; exit 1; }
  sleep 2
done

# 3. 前置校验：backend AutoMigrate 已建表
if ! docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
     -tAc "SELECT to_regclass('public.articles') IS NOT NULL" | grep -q t; then
  echo "错误: 目标库表结构不存在（articles）。请确认 backend 启动成功并完成 AutoMigrate" >&2
  exit 1
fi
log "目标库表结构已就绪"

# 4. 先落盘备份再动目标库
mkdir -p "${BACKUP_DIR}"
log "导出并备份源库到 ${BACKUP_FILE} ..."
docker exec "${SRC_CONTAINER}" pg_dump -U postgres -Fc "${DB_NAME}" | gzip > "${BACKUP_FILE}"
log "备份完成: $(du -h "${BACKUP_FILE}" | cut -f1)"

# 5. 目标库非空时交互确认（幂等提示，不静默覆盖）
if [ "${FORCE}" != "--force" ]; then
  EXISTING=$(docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
    -tAc "SELECT count(*) FROM articles")
  if [ "${EXISTING}" != "0" ]; then
    echo "警告: 目标库已有 ${EXISTING} 条文章数据。将清空 ${TABLES[*]} 后导入备份。" >&2
    read -r -p "是否继续？[y/N] " ANSWER
    [ "${ANSWER}" = "y" ] || [ "${ANSWER}" = "Y" ] || { echo "已取消"; exit 1; }
  fi
fi

# 6. 清空相关表并导入
log "清空目标表并导入备份..."
docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
  -c "TRUNCATE TABLE ${TABLES[*]// /,} RESTART IDENTITY CASCADE;"
# --clean --if-exists：目标表结构由 backend AutoMigrate 已建好，不带 --clean 时 pg_restore
# 对已存在对象报 "already exists" 错误并以退出码 2 结束，触发 set -e 使脚本提前退出，
# 行数对比验证（第 7 步）永远不会执行。--clean 先按依赖序 DROP 再重建 + 导数据，退出码 0。
gunzip -c "${BACKUP_FILE}" | docker compose exec -T "${COMPOSE_SERVICE}" \
  pg_restore -U postgres -d "${DB_NAME}" --clean --if-exists --no-owner --no-privileges

# 7. 行数对比验证
log "===== 迁移结果（源 → 目标）====="
for T in "${TABLES[@]}"; do
  SRC_N=$(docker exec "${SRC_CONTAINER}" psql -U postgres -d "${DB_NAME}" -tAc "SELECT count(*) FROM ${T}")
  DST_N=$(docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" -tAc "SELECT count(*) FROM ${T}")
  printf "%-24s %-10s %-10s\n" "${T}" "${SRC_N}" "${DST_N}"
done
log "迁移完成。备份文件: ${BACKUP_FILE}"
