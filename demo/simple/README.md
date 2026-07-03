# 智能快递柜系统 - 简化版

去掉 gRPC 和 etcd，只用 HTTP，更易运行，适合答辩演示。

## 快速开始

### 1. 初始化数据库

在 MySQL 上执行 `../deploy/init_external.sql`

### 2. 配置

修改 `etc/simple.yaml` 中的数据库连接信息（已配置好）

### 3. 运行

```bash
go mod tidy
cd simple
go run simple.go
```

### 4. 测试

打开 `../apidoc/demo.http`，把端口从 8888 改成 8888 即可使用。

## API 接口

所有接口都在 :8888 端口

### 公共接口
- POST /api/auth/register - 注册
- POST /api/auth/login - 登录

### 用户接口 (需要登录)
- GET /api/user/packages - 我的包裹
- POST /api/user/pickup - 取件

### 快递员接口 (需要登录)
- GET /api/courier/cabinets - 柜机列表
- GET /api/courier/cabinets/:id/boxes - 空闲柜口
- POST /api/courier/dropoff - 投件
- GET /api/courier/packages - 我的投件记录

### 管理员接口 (需要登录)
- POST /api/admin/cabinets - 创建柜机
- GET /api/admin/cabinets - 柜机列表
- POST /api/admin/cabinets/:id/boxes - 添加柜口
- GET /api/admin/cabinets/:id/status - 柜机状态
