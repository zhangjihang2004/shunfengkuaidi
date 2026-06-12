#!/bin/bash
set -e

echo "=== 顺丰快递员端 部署脚本 ==="

# 检查 Docker
if ! command -v docker &> /dev/null; then
    echo "错误: 请先安装 Docker"
    exit 1
fi

# 检查 .env
if [ ! -f .env ]; then
    echo "错误: 未找到 .env 文件，请先复制并修改配置"
    echo "cp .env.template .env && vim .env"
    exit 1
fi

echo ">>> 拉取最新代码..."
git pull origin main

echo ">>> 构建镜像..."
docker compose build --no-cache

echo ">>> 启动服务..."
docker compose down
docker compose up -d

echo ">>> 等待服务启动..."
sleep 15

echo ">>> 检查服务状态..."
docker compose ps

echo ">>> 健康检查..."
if curl -sf http://localhost:8889/health > /dev/null 2>&1; then
    echo "API 服务: 正常"
else
    echo "API 服务: 异常，请检查日志 docker compose logs courier-api"
fi

if curl -sf http://localhost:3000 > /dev/null 2>&1; then
    echo "前端服务: 正常"
else
    echo "前端服务: 异常，请检查日志 docker compose logs courier-web"
fi

echo ""
echo "=== 部署完成 ==="
echo "前端地址: http://你的服务器IP:3000"
echo "API 地址: http://你的服务器IP:8889"
