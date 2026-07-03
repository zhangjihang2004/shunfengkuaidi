# 智能快递柜系统设计文档

> 参考丰巢快递柜，基于 go-zero 微服务框架搭建。
> 目标：实现核心模块接口，保障毕业答辩功能完整、可演示。

- 日期：2026-06-25
- 框架：go-zero（go1.26.2）
- 架构：微服务（3 RPC + 1 网关）

## 1. 需求范围

| 维度 | 选择 |
|------|------|
| 角色 | 用户（role=1）、快递员（role=2）、管理员（role=3） |
| 核心流程 | 投件 → 取件 → 取件码闭环 |
| 存储 | MySQL + Redis |
| 柜机交互 | 纯接口模拟（不对接真实硬件） |
| 鉴权 | JWT |

### 核心业务闭环

1. 管理员创建柜机并为柜机添加柜口。
2. 快递员查询柜机与空闲柜口，投件：提交快递单号 + 收件人手机 + 柜机/柜口，系统分配柜口、生成 6 位取件码。
3. 收件人（用户）凭取件码取件：校验码 → 开柜（接口模拟）→ 完成取件，柜口释放为空闲。

### 非目标（YAGNI）

不做：支付/超时收费、短信通知、寄件流程、退件流程、真实硬件对接、监控告警。这些可在答辩中作为扩展点口述。

## 2. 整体架构

```
                    ┌─────────────────────────┐
   HTTP 请求 ──────▶ │   cabinet-api (网关)     │  JWT 鉴权、参数校验、聚合
                    │   go-zero REST API       │
                    └──────────┬──────────────┘
                               │ gRPC (经 etcd 发现)
            ┌──────────────────┼──────────────────┐
            ▼                  ▼                  ▼
     ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
     │ user-rpc    │    │ cabinet-rpc │    │ package-rpc │
     │ 账号+JWT签发│    │ 柜机+柜口   │    │ 投件+取件   │
     └─────┬───────┘    └─────┬───────┘    └─────┬───────┘
           │                  │                  │
           ▼                  ▼                  ▼
        MySQL              MySQL              MySQL+Redis
       (users表)         (cabinets/         (packages表 +
                          boxes表)            取件码存Redis)
```

### 服务发现

使用 etcd 做 RPC 服务发现。部署通过 `deploy/docker-compose.yml` 一键起 mysql / redis / etcd。

### 模块职责边界

- `user-rpc`：只管账号和签发 token，不知道柜机和包裹的存在。
- `cabinet-rpc`：只管柜机/柜口的物理状态（空闲/占用/故障），不知道包裹属于谁。
- `package-rpc`：业务核心。投件时调 cabinet-rpc 分配柜口，取件时调 cabinet-rpc 释放柜口，包裹与柜口绑定关系在这里维护。

### 目录结构

```
demo/
├── cabinet-api/         # 网关：HTTP 路由、JWT 中间件、聚合调用
├── user-rpc/            # 用户/快递员/管理员账号、登录、JWT 签发
├── cabinet-rpc/         # 柜机、柜口管理、分配/释放柜口
├── package-rpc/         # 投件、取件、取件码生成与校验
├── model/               # 共享：MySQL model（各服务按需引用）
├── common/              # 共享：错误码、JWT 工具、常量
├── deploy/              # docker-compose（mysql/redis/etcd 一键起）
├── apidoc/              # .http 请求集合，答辩演示用
└── docs/                # 设计文档、API 文档、答辩说明
```

## 3. 数据模型

三个服务各自独占数据库（库内分表），库名与 RPC 服务对应：`smart_cabinet_user`、`smart_cabinet_cabinet`、`smart_cabinet_package`。

### user-rpc：users 表

```sql
CREATE TABLE users (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  phone       VARCHAR(20)  NOT NULL UNIQUE,   -- 手机号登录
  password    VARCHAR(100) NOT NULL,           -- bcrypt 加密
  nickname    VARCHAR(50)  NOT NULL DEFAULT '',
  role        TINYINT      NOT NULL,           -- 1=用户 2=快递员 3=管理员
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### cabinet-rpc：cabinets / boxes 表

```sql
CREATE TABLE cabinets (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(50) NOT NULL,            -- 如"丰巢-XX小区"
  address     VARCHAR(200) NOT NULL,
  status      TINYINT     NOT NULL DEFAULT 1,  -- 1=正常 0=停用
  created_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE boxes (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  cabinet_id  BIGINT   NOT NULL,
  box_no      VARCHAR(20) NOT NULL,            -- 柜口编号 如"A-01"
  size        TINYINT  NOT NULL,               -- 1=小 2=中 3=大
  status      TINYINT  NOT NULL DEFAULT 0,     -- 0=空闲 1=占用 2=故障
  UNIQUE KEY uk_cabinet_box (cabinet_id, box_no)
);
```

### package-rpc：packages 表

```sql
CREATE TABLE packages (
  id            BIGINT PRIMARY KEY AUTO_INCREMENT,
  tracking_no   VARCHAR(50) NOT NULL UNIQUE,   -- 快递单号
  courier_id    BIGINT   NOT NULL,             -- 投件快递员
  user_phone    VARCHAR(20) NOT NULL,          -- 收件人手机
  cabinet_id    BIGINT   NOT NULL,
  box_id        BIGINT   NOT NULL,
  pickup_code   VARCHAR(10) NOT NULL,          -- 6位取件码
  status        TINYINT  NOT NULL DEFAULT 0,   -- 0=已投件待取 1=已取件 2=已退回
  stored_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  picked_at     DATETIME NULL,                 -- 取件时间
  INDEX idx_user_phone (user_phone),
  INDEX idx_pickup_code (pickup_code)
);
```

### Redis（package-rpc 使用）

- `pickup:{code}` → 取件码到 package_id 的映射，TTL 7 天，取件时快速校验。
- `token:logout:{userId}` → 用户登出黑名单（可选扩展点）。

### 取件码生成规则

6 位纯数字，生成后先查 Redis/库确认未被占用，冲突则重试，最多 3 次。生成成功后写入 packages 表并落 Redis。

### 跨服务数据约定

package-rpc 存 `cabinet_id` / `box_id` / `courier_id` 只是 ID 引用，不冗余名称。需要展示名称时由网关聚合调用对应 RPC 查询（例如取件历史列表显示柜机名，cabinet-api 调 cabinet-rpc 批量查）。避免数据冗余，体现微服务边界。

## 4. 接口设计

### cabinet-api（HTTP 网关）路由

JWT 中间件统一解析 token 并校验角色权限。

公共：

| 方法 | 路径 | 说明 | 鉴权 |
|------|------|------|------|
| POST | `/api/auth/register` | 注册（手机号+密码+角色） | 无 |
| POST | `/api/auth/login` | 登录，返回 JWT | 无 |

用户（role=1）：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/user/packages` | 我的包裹列表（按手机号匹配） |
| POST | `/api/user/pickup` | 取件（提交取件码 → 开柜 → 完成取件） |

快递员（role=2）：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/courier/cabinets` | 查询可选柜机列表 |
| GET | `/api/courier/cabinets/:id/boxes` | 查询某柜机空闲柜口 |
| POST | `/api/courier/dropoff` | 投件（单号+收件人手机+柜机id+柜口id → 分配 → 生成取件码） |
| GET | `/api/courier/packages` | 我的投件记录 |

管理员（role=3）：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/admin/cabinets` | 新增柜机 |
| GET | `/api/admin/cabinets` | 柜机列表 |
| POST | `/api/admin/cabinets/:id/boxes` | 给柜机添加柜口 |
| GET | `/api/admin/cabinets/:id/status` | 柜机状态概览（总柜口/空闲/占用） |

### RPC 接口（proto 关键方法）

**user-rpc**

```proto
service User {
  rpc Register(RegisterReq) returns (RegisterResp);
  rpc Login(LoginReq) returns (LoginResp);        // 返回 JWT + 用户信息
  rpc ValidateToken(ValidateReq) returns (UserInfoResp); // 网关中间件调
  rpc GetUserByPhone(GetUserByPhoneReq) returns (UserInfoResp);
}
```

**cabinet-rpc**

```proto
service Cabinet {
  rpc CreateCabinet(CreateCabinetReq) returns (CabinetResp);
  rpc ListCabinets(ListReq) returns (ListCabinetsResp);
  rpc AddBoxes(AddBoxesReq) returns (AddBoxesResp);
  rpc ListFreeBoxes(ListFreeBoxesReq) returns (ListBoxesResp);
  rpc AllocateBox(AllocateReq) returns (BoxResp);   // 占用某柜口
  rpc ReleaseBox(ReleaseReq) returns (Empty);        // 释放某柜口
  rpc CabinetStatus(CabinetStatusReq) returns (CabinetStatusResp);
}
```

**package-rpc**

```proto
service Package {
  rpc Dropoff(DropoffReq) returns (DropoffResp);     // 投件，返回取件码
  rpc Pickup(PickupReq) returns (PickupResp);        // 取件，校验取件码
  rpc ListByUser(ListByUserReq) returns (ListResp);  // 按手机号查
  rpc ListByCourier(ListByCourierReq) returns (ListResp); // 按快递员查
}
```

### 关键流程时序

投件：

```
courier → api/dropoff → package-rpc.Dropoff
                         ├─ 调 cabinet-rpc.AllocateBox(box_id) → 标记占用
                         ├─ 生成6位取件码，写 packages 表
                         ├─ Redis 存 pickup:{code} → package_id (TTL 7天)
                         └─ 返回取件码给快递员（快递员转告/短信收件人）
```

取件：

```
user → api/pickup(取件码) → package-rpc.Pickup
                              ├─ Redis 查 code → package_id，无则查库
                              ├─ 校验包裹状态=待取
                              ├─ 调 cabinet-rpc.ReleaseBox(box_id) → 标记空闲
                              ├─ 更新 packages: status=已取, picked_at=now
                              └─ 返回成功
```

## 5. 错误处理与并发

### 统一错误响应

HTTP 层统一 JSON 格式，符合 go-zero 默认风格：

```json
{ "code": 10001, "message": "取件码无效" }
```

错误码分段（放在 `common/errorx`）：

- `0` 成功
- `10xxx` 鉴权类（10001 手机号已注册 / 10002 密码错误 / 10003 token无效 / 10004 无权限）
- `20xxx` 柜机类（20001 柜机不存在 / 20002 柜口已占用 / 20003 无空闲柜口）
- `30xxx` 包裹类（30001 取件码无效 / 30002 包裹已取 / 30003 单号已存在）
- `40xxx` 系统类（40001 参数错误 / 50000 服务内部错误）

RPC 层用 `status.Error(codes.Code, msg)` 返回，网关统一捕获并转换成上面的 HTTP 格式。

### 关键并发处理

投件分配柜口的竞态：两个快递员同时投件抢同一柜口。处理方式——`AllocateBox` 用 MySQL 行条件更新：

```sql
UPDATE boxes SET status=1 WHERE id=? AND status=0
```

返回 affected rows，为 0 则说明被抢，返回"柜口已占用"错误（乐观锁/条件更新避免超分配）。

### 跨服务调用失败处理

package-rpc 调 cabinet-rpc 时：若 AllocateBox 失败则投件整体失败（不写 packages 表）；若 ReleaseBox 失败则记录告警日志但取件仍标记完成（柜口状态由补偿任务修复）。保证包裹状态正确，物理柜口有对账兜底（最终一致性与补偿思路）。

## 6. 测试策略（TDD）

- **model 层**：用 sqlmock 对 MySQL 起单元测试，避免依赖真实库。
- **logic 层**：mock RPC client，测核心分支（投件成功 / 柜口被抢 / 取件码无效 / 包裹已取）。
- **重点覆盖**：取件码生成唯一性、AllocateBox 条件更新、Pickup 幂等（同一码二次取件应失败）。
- **答辩演示用例**：完整跑通 注册快递员 → 管理员建柜机 → 快递员投件 → 用户注册 → 用户取件 一条链路，配合 `apidoc/` 下 `.http` 请求集合（VSCode REST Client 直接跑）。

## 7. 部署与启动

`deploy/docker-compose.yml` 一键启动 mysql / redis / etcd。三个 RPC 服务与一个 API 网关分别用 `go run` 启动，`deploy/` 下附启动脚本与初始化 SQL。

## 8. 答辩扩展点（口述，不实现）

支付与超时收费、短信通知、寄件流程、真实硬件对接、Prometheus 监控、分布式事务 Seata 接入。
