#!/bin/bash
echo "正在生成 user-rpc protobuf 代码..."
cd user-rpc
protoc --go_out=. --go-grpc_out=. user.proto || goctl rpc protoc user.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..

echo "正在生成 cabinet-rpc protobuf 代码..."
cd cabinet-rpc
protoc --go_out=. --go-grpc_out=. cabinet.proto || goctl rpc protoc cabinet.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..

echo "正在生成 package-rpc protobuf 代码..."
cd package-rpc
protoc --go_out=. --go-grpc_out=. package.proto || goctl rpc protoc package.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..

echo ""
echo "protobuf 代码生成完成！"
echo "现在运行: go mod tidy"
