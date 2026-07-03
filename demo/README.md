# 智能快递柜系统

基于 go-zero 框架的微服务项目，参考丰巢快递柜实现核心功能。

## 前置要求

- Go 1.21+
- Docker & Docker Compose (仅用于 Etcd)
- protoc & protoc-gen-go & protoc-gen-go-grpc

## 配置说明

已配置外部 MySQL 和 Redis：
- MySQL: 115.190.199.230:3306
- Redis: 115.190.199.230:6379
- Etcd: 本地 Docker (127.0.0.1:2379)

## 快速开始

### 1. 初始化数据库

在你的 MySQL 上执行 `deploy/init_external.sql` 脚本，创建所需的数据库和表。

### 2. 启动 Etcd (需要 Docker)

```bash
cd deploy
docker-compose -f docker-compose-external.yml up -d
cd ..
```

### 3. 安装工具依赖

```bash
# 安装 goctl
go install github.com/zeromicro/go-zero/tools/goctl@latest

# 安装 protoc-gen-go & protoc-gen-go-grpc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Windows: 需要下载 protoc 并加入 PATH
# https://github.com/protocolbuffers/protobuf/releases
```

### 4. 生成 protobuf 代码

```bash
# Windows
gen.bat

# Linux/Mac
chmod +x gen.sh && ./gen.sh
```

或者手动执行：
```bash
# 生成 user-rpc
cd user-rpc
goctl rpc protoc user.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..

# 生成 cabinet-rpc
cd cabinet-rpc
goctl rpc protoc cabinet.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..

# 生成 package-rpc
cd package-rpc
goctl rpc protoc package.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ..
```

### 5. 安装依赖

```bash
go mod tidy
```

### 6. 启动服务（按顺序，各开一个终端）

```bash
# 终端 1 - user-rpc
cd user-rpc
go run user.go

# 终端 2 - cabinet-rpc
cd cabinet-rpc
go run cabinet.go

# 终端 3 - package-rpc
cd package-rpc
go run package.go

# 终端 4 - cabinet-api
cd cabinet-api
go run cabinet-api.go
```

### 7. 测试 API

使用 VS Code 打开 `apidoc/demo.http`，安装 REST Client 插件，按顺序执行请求。

## 项目架构

```
┌─────────────────────────────────────────────────┐
│                   cabinet-api                    │
│              (HTTP Gateway :8888)               │
└────────────────┬────────────────────────────────┘
                 │
         ┌───────┴───────┐
         │               │
    ┌────▼──────┐ ┌────▼──────┐ ┌─────────────┐
    │ user-rpc  │ │cabinet-rpc│ │package-rpc  │
    │   :8080   │ │   :8081   │ │    :8082    │
    └────┬──────┘ └────┬──────┘ └────┬────────┘
         │             │             │
    ┌────▼──────┐ ┌────▼──────┐ ┌────▼──────┐
    │  MySQL    │ │   MySQL   │ │MySQL+Redis│
    │ (外部)    │ │  (外部)   │ │  (外部)    │
    └───────────┘ └───────────┘ └───────────┘
                 Etcd (本地 Docker)
```

## 核心流程

1. **管理员**：创建柜机 → 添加柜口
2. **快递员**：查看柜机 → 选择空闲柜口 → 投件 → 获取取件码
3. **用户**：查看包裹列表 → 凭取件码取件

## 演示步骤

参见 `apidoc/demo.http` 文件。
