#!/bin/bash

echo "=== 启动基础设施 ==="
cd deploy
docker-compose up -d
cd ..

echo "=== 等待服务启动 ==="
sleep 10

echo "=== 启动 user-rpc ==="
cd user-rpc
go run user.go &
USER_PID=$!
cd ..

echo "=== 启动 cabinet-rpc ==="
cd cabinet-rpc
go run cabinet.go &
CABINET_PID=$!
cd ..

echo "=== 启动 package-rpc ==="
cd package-rpc
go run package.go &
PACKAGE_PID=$!
cd ..

echo "=== 等待 RPC 服务启动 ==="
sleep 5

echo "=== 启动 cabinet-api ==="
cd cabinet-api
go run cabinet-api.go &
API_PID=$!
cd ..

echo ""
echo "=== 所有服务已启动 ==="
echo "cabinet-api: http://localhost:8888"
echo ""
echo "PID 列表:"
echo "user-rpc: $USER_PID"
echo "cabinet-rpc: $CABINET_PID"
echo "package-rpc: $PACKAGE_PID"
echo "cabinet-api: $API_PID"
echo ""
echo "按 Ctrl+C 停止所有服务"

trap 'kill $USER_PID $CABINET_PID $PACKAGE_PID $API_PID; cd deploy; docker-compose down' EXIT

wait
