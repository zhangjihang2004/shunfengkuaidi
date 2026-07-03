# 智能快递柜系统 - 部署说明

## 快速启动

1. 确保已安装 Docker 和 Go 1.21+
2. 进入项目根目录
3. 运行 `go mod tidy` 安装依赖
4. 运行 `cd deploy && docker-compose up -d` 启动数据库
5. 分别启动各个服务:
   - `cd user-rpc && go run user.go`
   - `cd cabinet-rpc && go run cabinet.go`
   - `cd package-rpc && go run package.go`
   - `cd cabinet-api && go run cabinet-api.go`

## 演示流程

使用 VS Code REST Client 打开 `apidoc/demo.http`，按顺序执行请求:

1. 注册管理员 (role=3)
2. 注册快递员 (role=2)
3. 注册用户 (role=1)
4. 管理员登录，获取 token
5. 使用管理员 token 创建柜机
6. 为柜机添加柜口
7. 快递员登录
8. 快递员查看柜机列表
9. 查看空闲柜口
10. 投件，获取取件码
11. 用户登录
12. 用户查看包裹列表
13. 使用取件码取件

## 技术架构

- 网关: cabinet-api (HTTP :8888)
- RPC 服务:
  - user-rpc (:8080) - 用户/账号
  - cabinet-rpc (:8081) - 柜机/柜口
  - package-rpc (:8082) - 包裹/投取件
- 基础设施:
  - MySQL :3306
  - Redis :6379
  - Etcd :2379
