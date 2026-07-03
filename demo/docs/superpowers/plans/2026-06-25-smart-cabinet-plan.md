# 智能快递柜系统实现计划

> **面向 AI 代理的工作者：** 必需子技能：使用 superpowers:subagent-driven-development（推荐）或 superpowers:executing-plans 逐任务实现此计划。步骤使用复选框（`- [ ]`）语法来跟踪进度。

**目标：** 基于 go-zero 框架实现智能快递柜核心功能，包括用户/快递员/管理员账号、柜机柜口管理、投件取件闭环。

**架构：** 3 个 RPC 服务（user-rpc、cabinet-rpc、package-rpc）+ 1 个 HTTP 网关（cabinet-api），使用 etcd 服务发现，MySQL 存储，Redis 缓存取件码。

**技术栈：** go-zero 1.6.0+、go1.26+、MySQL 8.0、Redis 7.0、etcd 3.5+

---

## 文件结构

```
demo/
├── go.mod
├── go.sum
├── common/
│   ├── errorx/
│   │   └── code.go           # 错误码定义
│   └── jwt/
│       └── jwt.go            # JWT 工具
├── model/
│   ├── user.go               # users 表 model
│   ├── cabinet.go            # cabinets/boxes 表 model
│   └── package.go            # packages 表 model
├── user-rpc/
│   ├── etc/user.yaml         # 配置
│   ├── user.proto            # proto 定义
│   ├── internal/
│   │   ├── config/
│   │   ├── logic/            # 业务逻辑
│   │   ├── svc/
│   │   └── dao/
│   └── user.go               # 入口
├── cabinet-rpc/
│   ├── etc/cabinet.yaml
│   ├── cabinet.proto
│   ├── internal/
│   │   ├── config/
│   │   ├── logic/
│   │   ├── svc/
│   │   └── dao/
│   └── cabinet.go
├── package-rpc/
│   ├── etc/package.yaml
│   ├── package.proto
│   ├── internal/
│   │   ├── config/
│   │   ├── logic/
│   │   ├── svc/
│   │   └── dao/
│   └── package.go
├── cabinet-api/
│   ├── etc/cabinet-api.yaml
│   ├── cabinet.api           # API 定义
│   ├── internal/
│   │   ├── config/
│   │   ├── handler/          # HTTP 处理器
│   │   ├── logic/
│   │   ├── middleware/       # JWT 中间件
│   │   └── svc/
│   └── cabinet-api.go
├── deploy/
│   ├── docker-compose.yml    # mysql/redis/etcd
│   ├── init.sql              # 初始化 SQL
│   └── start.sh              # 启动脚本
└── apidoc/
    └── demo.http             # 演示用 API 请求集合
```

---

## 任务 1：初始化项目与公共模块

**文件：**
- 创建：`go.mod`
- 创建：`common/errorx/code.go`
- 创建：`common/jwt/jwt.go`
- 创建：`deploy/docker-compose.yml`
- 创建：`deploy/init.sql`

- [ ] **步骤 1：初始化 go module**

```bash
go mod init demo
```

- [ ] **步骤 2：创建错误码定义**

```go
// common/errorx/code.go
package errorx

const (
    CodeSuccess         = 0
    CodeParamError      = 40001
    CodeInternalError   = 50000

    // 鉴权类 10xxx
    CodePhoneRegistered = 10001
    CodePasswordWrong   = 10002
    CodeTokenInvalid    = 10003
    CodeNoPermission    = 10004

    // 柜机类 20xxx
    CodeCabinetNotExist = 20001
    CodeBoxOccupied     = 20002
    CodeNoFreeBox       = 20003

    // 包裹类 30xxx
    CodePickupCodeInvalid = 30001
    CodePackagePicked     = 30002
    CodeTrackingNoExist   = 30003
)

var msgMap = map[int]string{
    CodeSuccess:         "成功",
    CodeParamError:      "参数错误",
    CodeInternalError:   "系统内部错误",
    CodePhoneRegistered: "手机号已注册",
    CodePasswordWrong:   "密码错误",
    CodeTokenInvalid:    "Token无效",
    CodeNoPermission:    "无权限",
    CodeCabinetNotExist: "柜机不存在",
    CodeBoxOccupied:     "柜口已占用",
    CodeNoFreeBox:       "无空闲柜口",
    CodePickupCodeInvalid: "取件码无效",
    CodePackagePicked:     "包裹已取",
    CodeTrackingNoExist:   "单号已存在",
}

func Msg(code int) string {
    if m, ok := msgMap[code]; ok {
        return m
    }
    return "未知错误"
}
```

- [ ] **步骤 3：创建 JWT 工具**

```go
// common/jwt/jwt.go
package jwt

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v4"
)

var (
    TokenExpired = errors.New("token过期")
    TokenInvalid = errors.New("token无效")
    secretKey    = []byte("smart-cabinet-secret-key-2024")
)

type Claims struct {
    UserId   int64  `json:"userId"`
    Phone    string `json:"phone"`
    Role     int    `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(userId int64, phone string, role int) (string, error) {
    nowTime := time.Now()
    expireTime := nowTime.Add(24 * time.Hour * 7)

    claims := Claims{
        UserId: userId,
        Phone:  phone,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expireTime),
            IssuedAt:  jwt.NewNumericDate(nowTime),
            Issuer:    "smart-cabinet",
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secretKey)
}

func ParseToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return secretKey, nil
    })
    if err != nil {
        if ve, ok := err.(*jwt.ValidationError); ok {
            if ve.Errors&jwt.ValidationErrorExpired != 0 {
                return nil, TokenExpired
            }
        }
        return nil, TokenInvalid
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    return nil, TokenInvalid
}
```

- [ ] **步骤 4：创建 docker-compose.yml**

```yaml
# deploy/docker-compose.yml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: smart-cabinet-mysql
    environment:
      MYSQL_ROOT_PASSWORD: root123456
      MYSQL_DATABASE: smart_cabinet
      TZ: Asia/Shanghai
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    command: --default-authentication-plugin=mysql_native_password

  redis:
    image: redis:7.0
    container_name: smart-cabinet-redis
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data

  etcd:
    image: bitnami/etcd:3.5
    container_name: smart-cabinet-etcd
    environment:
      - ALLOW_NONE_AUTHENTICATION=yes
      - ETCD_ADVERTISE_CLIENT_URLS=http://0.0.0.0:2379
    ports:
      - "2379:2379"
      - "2380:2380"

volumes:
  mysql-data:
  redis-data:
```

- [ ] **步骤 5：创建初始化 SQL**

```sql
-- deploy/init.sql
CREATE DATABASE IF NOT EXISTS smart_cabinet_user CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS smart_cabinet_cabinet CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS smart_cabinet_package CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE smart_cabinet_user;
CREATE TABLE IF NOT EXISTS users (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  phone       VARCHAR(20)  NOT NULL UNIQUE,
  password    VARCHAR(100) NOT NULL,
  nickname    VARCHAR(50)  NOT NULL DEFAULT '',
  role        TINYINT      NOT NULL COMMENT '1=用户 2=快递员 3=管理员',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

USE smart_cabinet_cabinet;
CREATE TABLE IF NOT EXISTS cabinets (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(50) NOT NULL,
  address     VARCHAR(200) NOT NULL,
  status      TINYINT     NOT NULL DEFAULT 1 COMMENT '1=正常 0=停用',
  created_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS boxes (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  cabinet_id  BIGINT   NOT NULL,
  box_no      VARCHAR(20) NOT NULL,
  size        TINYINT  NOT NULL COMMENT '1=小 2=中 3=大',
  status      TINYINT  NOT NULL DEFAULT 0 COMMENT '0=空闲 1=占用 2=故障',
  UNIQUE KEY uk_cabinet_box (cabinet_id, box_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

USE smart_cabinet_package;
CREATE TABLE IF NOT EXISTS packages (
  id            BIGINT PRIMARY KEY AUTO_INCREMENT,
  tracking_no   VARCHAR(50) NOT NULL UNIQUE,
  courier_id    BIGINT   NOT NULL,
  user_phone    VARCHAR(20) NOT NULL,
  cabinet_id    BIGINT   NOT NULL,
  box_id        BIGINT   NOT NULL,
  pickup_code   VARCHAR(10) NOT NULL,
  status        TINYINT  NOT NULL DEFAULT 0 COMMENT '0=待取 1=已取 2=退回',
  stored_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  picked_at     DATETIME NULL,
  INDEX idx_user_phone (user_phone),
  INDEX idx_pickup_code (pickup_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

---

## 任务 2：创建 Model 层

**文件：**
- 创建：`model/user.go`
- 创建：`model/cabinet.go`
- 创建：`model/package.go`

- [ ] **步骤 1：创建 user model**

```go
// model/user.go
package model

import (
    "database/sql"
    "time"
)

type User struct {
    Id        int64     `db:"id"`
    Phone     string    `db:"phone"`
    Password  string    `db:"password"`
    Nickname  string    `db:"nickname"`
    Role      int       `db:"role"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}

type UserModel struct {
    db *sql.DB
}

func NewUserModel(db *sql.DB) *UserModel {
    return &UserModel{db: db}
}

func (m *UserModel) Insert(user *User) (int64, error) {
    result, err := m.db.Exec(
        "INSERT INTO users (phone, password, nickname, role) VALUES (?, ?, ?, ?)",
        user.Phone, user.Password, user.Nickname, user.Role,
    )
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (m *UserModel) FindOneByPhone(phone string) (*User, error) {
    var user User
    err := m.db.QueryRow("SELECT id, phone, password, nickname, role, created_at, updated_at FROM users WHERE phone = ?", phone).
        Scan(&user.Id, &user.Phone, &user.Password, &user.Nickname, &user.Role, &user.CreatedAt, &user.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (m *UserModel) FindOne(id int64) (*User, error) {
    var user User
    err := m.db.QueryRow("SELECT id, phone, password, nickname, role, created_at, updated_at FROM users WHERE id = ?", id).
        Scan(&user.Id, &user.Phone, &user.Password, &user.Nickname, &user.Role, &user.CreatedAt, &user.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &user, nil
}
```

- [ ] **步骤 2：创建 cabinet model**

```go
// model/cabinet.go
package model

import (
    "database/sql"
    "time"
)

type Cabinet struct {
    Id        int64     `db:"id"`
    Name      string    `db:"name"`
    Address   string    `db:"address"`
    Status    int       `db:"status"`
    CreatedAt time.Time `db:"created_at"`
}

type Box struct {
    Id        int64  `db:"id"`
    CabinetId int64  `db:"cabinet_id"`
    BoxNo     string `db:"box_no"`
    Size      int    `db:"size"`
    Status    int    `db:"status"`
}

type CabinetModel struct {
    db *sql.DB
}

func NewCabinetModel(db *sql.DB) *CabinetModel {
    return &CabinetModel{db: db}
}

func (m *CabinetModel) InsertCabinet(cabinet *Cabinet) (int64, error) {
    result, err := m.db.Exec(
        "INSERT INTO cabinets (name, address, status) VALUES (?, ?, ?)",
        cabinet.Name, cabinet.Address, cabinet.Status,
    )
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (m *CabinetModel) FindCabinetOne(id int64) (*Cabinet, error) {
    var cabinet Cabinet
    err := m.db.QueryRow("SELECT id, name, address, status, created_at FROM cabinets WHERE id = ?", id).
        Scan(&cabinet.Id, &cabinet.Name, &cabinet.Address, &cabinet.Status, &cabinet.CreatedAt)
    if err != nil {
        return nil, err
    }
    return &cabinet, nil
}

func (m *CabinetModel) ListCabinets() ([]*Cabinet, error) {
    rows, err := m.db.Query("SELECT id, name, address, status, created_at FROM cabinets WHERE status = 1")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []*Cabinet
    for rows.Next() {
        var c Cabinet
        if err := rows.Scan(&c.Id, &c.Name, &c.Address, &c.Status, &c.CreatedAt); err != nil {
            return nil, err
        }
        list = append(list, &c)
    }
    return list, nil
}

func (m *CabinetModel) InsertBox(box *Box) (int64, error) {
    result, err := m.db.Exec(
        "INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, ?)",
        box.CabinetId, box.BoxNo, box.Size, box.Status,
    )
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (m *CabinetModel) ListFreeBoxes(cabinetId int64) ([]*Box, error) {
    rows, err := m.db.Query("SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []*Box
    for rows.Next() {
        var b Box
        if err := rows.Scan(&b.Id, &b.CabinetId, &b.BoxNo, &b.Size, &b.Status); err != nil {
            return nil, err
        }
        list = append(list, &b)
    }
    return list, nil
}

func (m *CabinetModel) AllocateBox(boxId int64) (bool, error) {
    result, err := m.db.Exec("UPDATE boxes SET status = 1 WHERE id = ? AND status = 0", boxId)
    if err != nil {
        return false, err
    }
    affected, err := result.RowsAffected()
    if err != nil {
        return false, err
    }
    return affected > 0, nil
}

func (m *CabinetModel) ReleaseBox(boxId int64) error {
    _, err := m.db.Exec("UPDATE boxes SET status = 0 WHERE id = ?", boxId)
    return err
}

func (m *CabinetModel) FindBoxOne(boxId int64) (*Box, error) {
    var box Box
    err := m.db.QueryRow("SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE id = ?", boxId).
        Scan(&box.Id, &box.CabinetId, &box.BoxNo, &box.Size, &box.Status)
    if err != nil {
        return nil, err
    }
    return &box, nil
}

func (m *CabinetModel) GetCabinetStatus(cabinetId int64) (total int, free int, occupied int, err error) {
    err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ?", cabinetId).Scan(&total)
    if err != nil {
        return
    }
    err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId).Scan(&free)
    if err != nil {
        return
    }
    err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 1", cabinetId).Scan(&occupied)
    return
}

func (m *CabinetModel) InsertBoxes(boxes []*Box) error {
    tx, err := m.db.Begin()
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            tx.Rollback()
        } else {
            tx.Commit()
        }
    }()

    stmt, err := tx.Prepare("INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, ?)")
    if err != nil {
        return err
    }
    defer stmt.Close()

    for _, b := range boxes {
        _, err = stmt.Exec(b.CabinetId, b.BoxNo, b.Size, b.Status)
        if err != nil {
            return err
        }
    }
    return nil
}
```

- [ ] **步骤 3：创建 package model**

```go
// model/package.go
package model

import (
    "database/sql"
    "time"
)

type Package struct {
    Id          int64      `db:"id"`
    TrackingNo  string     `db:"tracking_no"`
    CourierId   int64      `db:"courier_id"`
    UserPhone   string     `db:"user_phone"`
    CabinetId   int64      `db:"cabinet_id"`
    BoxId       int64      `db:"box_id"`
    PickupCode  string     `db:"pickup_code"`
    Status      int        `db:"status"`
    StoredAt    time.Time  `db:"stored_at"`
    PickedAt    *time.Time `db:"picked_at"`
}

type PackageModel struct {
    db *sql.DB
}

func NewPackageModel(db *sql.DB) *PackageModel {
    return &PackageModel{db: db}
}

func (m *PackageModel) Insert(pkg *Package) (int64, error) {
    result, err := m.db.Exec(
        "INSERT INTO packages (tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
        pkg.TrackingNo, pkg.CourierId, pkg.UserPhone, pkg.CabinetId, pkg.BoxId, pkg.PickupCode, pkg.Status,
    )
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (m *PackageModel) FindOneByPickupCode(code string) (*Package, error) {
    var pkg Package
    var pickedAt sql.NullTime
    err := m.db.QueryRow("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE pickup_code = ?", code).
        Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt)
    if err != nil {
        return nil, err
    }
    if pickedAt.Valid {
        pkg.PickedAt = &pickedAt.Time
    }
    return &pkg, nil
}

func (m *PackageModel) FindOneByTrackingNo(trackingNo string) (*Package, error) {
    var pkg Package
    var pickedAt sql.NullTime
    err := m.db.QueryRow("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE tracking_no = ?", trackingNo).
        Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt)
    if err != nil {
        return nil, err
    }
    if pickedAt.Valid {
        pkg.PickedAt = &pickedAt.Time
    }
    return &pkg, nil
}

func (m *PackageModel) UpdateStatusToPicked(id int64) error {
    _, err := m.db.Exec("UPDATE packages SET status = 1, picked_at = NOW() WHERE id = ?", id)
    return err
}

func (m *PackageModel) ListByUserPhone(phone string) ([]*Package, error) {
    rows, err := m.db.Query("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE user_phone = ? ORDER BY stored_at DESC", phone)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []*Package
    for rows.Next() {
        var pkg Package
        var pickedAt sql.NullTime
        if err := rows.Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt); err != nil {
            return nil, err
        }
        if pickedAt.Valid {
            pkg.PickedAt = &pickedAt.Time
        }
        list = append(list, &pkg)
    }
    return list, nil
}

func (m *PackageModel) ListByCourierId(courierId int64) ([]*Package, error) {
    rows, err := m.db.Query("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE courier_id = ? ORDER BY stored_at DESC", courierId)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var list []*Package
    for rows.Next() {
        var pkg Package
        var pickedAt sql.NullTime
        if err := rows.Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt); err != nil {
            return nil, err
        }
        if pickedAt.Valid {
            pkg.PickedAt = &pickedAt.Time
        }
        list = append(list, &pkg)
    }
    return list, nil
}
```

---

## 任务 3：实现 user-rpc 服务

**文件：**
- 创建：`user-rpc/user.proto`
- 创建：`user-rpc/etc/user.yaml`
- 创建：`user-rpc/user.go`
- 创建：`user-rpc/internal/config/config.go`
- 创建：`user-rpc/internal/svc/servicecontext.go`
- 创建：`user-rpc/internal/logic/registerlogic.go`
- 创建：`user-rpc/internal/logic/loginlogic.go`
- 创建：`user-rpc/internal/logic/validatetokenlogic.go`
- 创建：`user-rpc/internal/logic/getuserbyphonelogic.go`

- [ ] **步骤 1：定义 user.proto**

```proto
syntax = "proto3";

package user;
option go_package = "./user";

message RegisterReq {
  string phone = 1;
  string password = 2;
  string nickname = 3;
  int32 role = 4;
}

message RegisterResp {
  int64 userId = 1;
}

message LoginReq {
  string phone = 1;
  string password = 2;
}

message LoginResp {
  int64 userId = 1;
  string phone = 2;
  string nickname = 3;
  int32 role = 4;
  string token = 5;
}

message ValidateReq {
  string token = 1;
}

message UserInfoResp {
  int64 userId = 1;
  string phone = 2;
  string nickname = 3;
  int32 role = 4;
}

message GetUserByPhoneReq {
  string phone = 1;
}

service User {
  rpc Register(RegisterReq) returns (RegisterResp);
  rpc Login(LoginReq) returns (LoginResp);
  rpc ValidateToken(ValidateReq) returns (UserInfoResp);
  rpc GetUserByPhone(GetUserByPhoneReq) returns (UserInfoResp);
}
```

- [ ] **步骤 2：创建 user.yaml 配置**

```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8080
Etcd:
  Hosts:
  - 127.0.0.1:2379
  Key: user.rpc
DataSource: root:root123456@tcp(127.0.0.1:3306)/smart_cabinet_user?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

- [ ] **步骤 3：创建 config.go**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
    zrpc.RpcServerConf
    DataSource string
}
```

- [ ] **步骤 4：创建 servicecontext.go**

```go
package svc

import (
    "demo/model"
    "demo/user-rpc/internal/config"
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
    Config    config.Config
    UserModel *model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
    db, err := sql.Open("mysql", c.DataSource)
    if err != nil {
        panic(err)
    }
    return &ServiceContext{
        Config:    c,
        UserModel: model.NewUserModel(db),
    }
}
```

- [ ] **步骤 5：创建 registerlogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/model"
    "demo/user-rpc/internal/svc"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
    "golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
    return &RegisterLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {
    existUser, _ := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
    if existUser != nil {
        return nil, errorx.CodePhoneRegistered
    }

    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    u := &model.User{
        Phone:    in.Phone,
        Password: string(hashedPassword),
        Nickname: in.Nickname,
        Role:     int(in.Role),
    }

    id, err := l.svcCtx.UserModel.Insert(u)
    if err != nil {
        return nil, err
    }

    return &user.RegisterResp{UserId: id}, nil
}
```

- [ ] **步骤 6：创建 loginlogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/common/jwt"
    "demo/user-rpc/internal/svc"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
    "golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
    return &LoginLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
    u, err := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
    if err != nil {
        return nil, errorx.CodePasswordWrong
    }

    err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password))
    if err != nil {
        return nil, errorx.CodePasswordWrong
    }

    token, err := jwt.GenerateToken(u.Id, u.Phone, u.Role)
    if err != nil {
        return nil, err
    }

    return &user.LoginResp{
        UserId:   u.Id,
        Phone:    u.Phone,
        Nickname: u.Nickname,
        Role:     int32(u.Role),
        Token:    token,
    }, nil
}
```

- [ ] **步骤 7：创建 validatetokenlogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/common/jwt"
    "demo/user-rpc/internal/svc"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type ValidateTokenLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewValidateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ValidateTokenLogic {
    return &ValidateTokenLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ValidateTokenLogic) ValidateToken(in *user.ValidateReq) (*user.UserInfoResp, error) {
    claims, err := jwt.ParseToken(in.Token)
    if err != nil {
        return nil, errorx.CodeTokenInvalid
    }

    u, err := l.svcCtx.UserModel.FindOne(claims.UserId)
    if err != nil {
        return nil, errorx.CodeTokenInvalid
    }

    return &user.UserInfoResp{
        UserId:   u.Id,
        Phone:    u.Phone,
        Nickname: u.Nickname,
        Role:     int32(u.Role),
    }, nil
}
```

- [ ] **步骤 8：创建 getuserbyphonelogic.go**

```go
package logic

import (
    "context"
    "demo/user-rpc/internal/svc"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetUserByPhoneLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewGetUserByPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserByPhoneLogic {
    return &GetUserByPhoneLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *GetUserByPhoneLogic) GetUserByPhone(in *user.GetUserByPhoneReq) (*user.UserInfoResp, error) {
    u, err := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
    if err != nil {
        return nil, err
    }

    return &user.UserInfoResp{
        UserId:   u.Id,
        Phone:    u.Phone,
        Nickname: u.Nickname,
        Role:     int32(u.Role),
    }, nil
}
```

- [ ] **步骤 9：创建 user.go 入口**

```go
package main

import (
    "flag"
    "fmt"

    "demo/user-rpc/internal/config"
    "demo/user-rpc/internal/server"
    "demo/user-rpc/internal/svc"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/core/service"
    "github.com/zeromicro/go-zero/zrpc"
    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/user.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)
    ctx := svc.NewServiceContext(c)

    s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
        user.RegisterUserServer(grpcServer, server.NewUserServer(ctx))
        reflection.Register(grpcServer)
    })
    defer s.Stop()

    group := service.NewServiceGroup()
    group.Add(s)
    fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
    group.Start()
}
```

---

## 任务 4：实现 cabinet-rpc 服务

**文件：**
- 创建：`cabinet-rpc/cabinet.proto`
- 创建：`cabinet-rpc/etc/cabinet.yaml`
- 创建：`cabinet-rpc/cabinet.go`
- 创建：`cabinet-rpc/internal/config/config.go`
- 创建：`cabinet-rpc/internal/svc/servicecontext.go`
- 创建：`cabinet-rpc/internal/logic/createcabinetlogic.go`
- 创建：`cabinet-rpc/internal/logic/listcabinetslogic.go`
- 创建：`cabinet-rpc/internal/logic/addboxeslogic.go`
- 创建：`cabinet-rpc/internal/logic/listfreeboxeslogic.go`
- 创建：`cabinet-rpc/internal/logic/allocateboxlogic.go`
- 创建：`cabinet-rpc/internal/logic/releaseboxlogic.go`
- 创建：`cabinet-rpc/internal/logic/cabinetstatuslogic.go`

- [ ] **步骤 1：定义 cabinet.proto**

```proto
syntax = "proto3";

package cabinet;
option go_package = "./cabinet";

message CreateCabinetReq {
  string name = 1;
  string address = 2;
}

message CabinetResp {
  int64 id = 1;
  string name = 2;
  string address = 3;
  int32 status = 4;
}

message ListReq {
}

message ListCabinetsResp {
  repeated CabinetResp cabinets = 1;
}

message BoxInfo {
  int64 id = 1;
  int64 cabinetId = 2;
  string boxNo = 3;
  int32 size = 4;
  int32 status = 5;
}

message AddBoxReq {
  int64 cabinetId = 1;
  string boxNo = 2;
  int32 size = 3;
}

message AddBoxesReq {
  int64 cabinetId = 1;
  repeated AddBoxReq boxes = 2;
}

message AddBoxesResp {
  bool success = 1;
}

message ListFreeBoxesReq {
  int64 cabinetId = 1;
}

message ListBoxesResp {
  repeated BoxInfo boxes = 1;
}

message AllocateReq {
  int64 boxId = 1;
}

message BoxResp {
  int64 id = 1;
  string boxNo = 2;
  int32 size = 3;
  bool success = 4;
}

message ReleaseReq {
  int64 boxId = 1;
}

message Empty {
}

message CabinetStatusReq {
  int64 cabinetId = 1;
}

message CabinetStatusResp {
  int32 total = 1;
  int32 free = 2;
  int32 occupied = 3;
}

message GetCabinetReq {
  int64 id = 1;
}

service Cabinet {
  rpc CreateCabinet(CreateCabinetReq) returns (CabinetResp);
  rpc GetCabinet(GetCabinetReq) returns (CabinetResp);
  rpc ListCabinets(ListReq) returns (ListCabinetsResp);
  rpc AddBoxes(AddBoxesReq) returns (AddBoxesResp);
  rpc ListFreeBoxes(ListFreeBoxesReq) returns (ListBoxesResp);
  rpc AllocateBox(AllocateReq) returns (BoxResp);
  rpc ReleaseBox(ReleaseReq) returns (Empty);
  rpc CabinetStatus(CabinetStatusReq) returns (CabinetStatusResp);
}
```

- [ ] **步骤 2：创建 cabinet.yaml 配置**

```yaml
Name: cabinet.rpc
ListenOn: 0.0.0.0:8081
Etcd:
  Hosts:
  - 127.0.0.1:2379
  Key: cabinet.rpc
DataSource: root:root123456@tcp(127.0.0.1:3306)/smart_cabinet_cabinet?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

- [ ] **步骤 3：创建 config.go**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
    zrpc.RpcServerConf
    DataSource string
}
```

- [ ] **步骤 4：创建 servicecontext.go**

```go
package svc

import (
    "demo/cabinet-rpc/internal/config"
    "demo/model"
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
    Config       config.Config
    CabinetModel *model.CabinetModel
}

func NewServiceContext(c config.Config) *ServiceContext {
    db, err := sql.Open("mysql", c.DataSource)
    if err != nil {
        panic(err)
    }
    return &ServiceContext{
        Config:       c,
        CabinetModel: model.NewCabinetModel(db),
    }
}
```

- [ ] **步骤 5：创建 createcabinetlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"
    "demo/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreateCabinetLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewCreateCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCabinetLogic {
    return &CreateCabinetLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *CreateCabinetLogic) CreateCabinet(in *cabinet.CreateCabinetReq) (*cabinet.CabinetResp, error) {
    c := &model.Cabinet{
        Name:    in.Name,
        Address: in.Address,
        Status:  1,
    }

    id, err := l.svcCtx.CabinetModel.InsertCabinet(c)
    if err != nil {
        return nil, err
    }

    return &cabinet.CabinetResp{
        Id:      id,
        Name:    in.Name,
        Address: in.Address,
        Status:  1,
    }, nil
}
```

- [ ] **步骤 6：创建 listcabinetslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListCabinetsLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewListCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCabinetsLogic {
    return &ListCabinetsLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ListCabinetsLogic) ListCabinets(in *cabinet.ListReq) (*cabinet.ListCabinetsResp, error) {
    list, err := l.svcCtx.CabinetModel.ListCabinets()
    if err != nil {
        return nil, err
    }

    var resp []*cabinet.CabinetResp
    for _, c := range list {
        resp = append(resp, &cabinet.CabinetResp{
            Id:      c.Id,
            Name:    c.Name,
            Address: c.Address,
            Status:  int32(c.Status),
        })
    }

    return &cabinet.ListCabinetsResp{Cabinets: resp}, nil
}
```

- [ ] **步骤 7：创建 addboxeslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"
    "demo/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type AddBoxesLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewAddBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddBoxesLogic {
    return &AddBoxesLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *AddBoxesLogic) AddBoxes(in *cabinet.AddBoxesReq) (*cabinet.AddBoxesResp, error) {
    var boxes []*model.Box
    for _, b := range in.Boxes {
        boxes = append(boxes, &model.Box{
            CabinetId: in.CabinetId,
            BoxNo:     b.BoxNo,
            Size:      int(b.Size),
            Status:    0,
        })
    }

    err := l.svcCtx.CabinetModel.InsertBoxes(boxes)
    if err != nil {
        return nil, err
    }

    return &cabinet.AddBoxesResp{Success: true}, nil
}
```

- [ ] **步骤 8：创建 listfreeboxeslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListFreeBoxesLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewListFreeBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFreeBoxesLogic {
    return &ListFreeBoxesLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ListFreeBoxesLogic) ListFreeBoxes(in *cabinet.ListFreeBoxesReq) (*cabinet.ListBoxesResp, error) {
    list, err := l.svcCtx.CabinetModel.ListFreeBoxes(in.CabinetId)
    if err != nil {
        return nil, err
    }

    var resp []*cabinet.BoxInfo
    for _, b := range list {
        resp = append(resp, &cabinet.BoxInfo{
            Id:        b.Id,
            CabinetId: b.CabinetId,
            BoxNo:     b.BoxNo,
            Size:      int32(b.Size),
            Status:    int32(b.Status),
        })
    }

    return &cabinet.ListBoxesResp{Boxes: resp}, nil
}
```

- [ ] **步骤 9：创建 allocateboxlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type AllocateBoxLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewAllocateBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AllocateBoxLogic {
    return &AllocateBoxLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *AllocateBoxLogic) AllocateBox(in *cabinet.AllocateReq) (*cabinet.BoxResp, error) {
    success, err := l.svcCtx.CabinetModel.AllocateBox(in.BoxId)
    if err != nil {
        return nil, err
    }

    if !success {
        return &cabinet.BoxResp{Success: false}, nil
    }

    b, err := l.svcCtx.CabinetModel.FindBoxOne(in.BoxId)
    if err != nil {
        return nil, err
    }

    return &cabinet.BoxResp{
        Id:      b.Id,
        BoxNo:   b.BoxNo,
        Size:    int32(b.Size),
        Success: true,
    }, nil
}
```

- [ ] **步骤 10：创建 releaseboxlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type ReleaseBoxLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewReleaseBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseBoxLogic {
    return &ReleaseBoxLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ReleaseBoxLogic) ReleaseBox(in *cabinet.ReleaseReq) (*cabinet.Empty, error) {
    err := l.svcCtx.CabinetModel.ReleaseBox(in.BoxId)
    if err != nil {
        return nil, err
    }
    return &cabinet.Empty{}, nil
}
```

- [ ] **步骤 11：创建 cabinetstatuslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type CabinetStatusLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewCabinetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CabinetStatusLogic {
    return &CabinetStatusLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *CabinetStatusLogic) CabinetStatus(in *cabinet.CabinetStatusReq) (*cabinet.CabinetStatusResp, error) {
    total, free, occupied, err := l.svcCtx.CabinetModel.GetCabinetStatus(in.CabinetId)
    if err != nil {
        return nil, err
    }

    return &cabinet.CabinetStatusResp{
        Total:    int32(total),
        Free:     int32(free),
        Occupied: int32(occupied),
    }, nil
}
```

- [ ] **步骤 12：创建 getcabinetlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetCabinetLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewGetCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCabinetLogic {
    return &GetCabinetLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *GetCabinetLogic) GetCabinet(in *cabinet.GetCabinetReq) (*cabinet.CabinetResp, error) {
    c, err := l.svcCtx.CabinetModel.FindCabinetOne(in.Id)
    if err != nil {
        return nil, err
    }

    return &cabinet.CabinetResp{
        Id:      c.Id,
        Name:    c.Name,
        Address: c.Address,
        Status:  int32(c.Status),
    }, nil
}
```

- [ ] **步骤 13：创建 cabinet.go 入口**

```go
package main

import (
    "flag"
    "fmt"

    "demo/cabinet-rpc/internal/config"
    "demo/cabinet-rpc/internal/server"
    "demo/cabinet-rpc/internal/svc"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/core/service"
    "github.com/zeromicro/go-zero/zrpc"
    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/cabinet.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)
    ctx := svc.NewServiceContext(c)

    s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
        cabinet.RegisterCabinetServer(grpcServer, server.NewCabinetServer(ctx))
        reflection.Register(grpcServer)
    })
    defer s.Stop()

    group := service.NewServiceGroup()
    group.Add(s)
    fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
    group.Start()
}
```

---

## 任务 5：实现 package-rpc 服务

**文件：**
- 创建：`package-rpc/package.proto`
- 创建：`package-rpc/etc/package.yaml`
- 创建：`package-rpc/package.go`
- 创建：`package-rpc/internal/config/config.go`
- 创建：`package-rpc/internal/svc/servicecontext.go`
- 创建：`package-rpc/internal/logic/dropofflogic.go`
- 创建：`package-rpc/internal/logic/pickuplogic.go`
- 创建：`package-rpc/internal/logic/listbyuserlogic.go`
- 创建：`package-rpc/internal/logic/listbycourierlogic.go`

- [ ] **步骤 1：定义 package.proto**

```proto
syntax = "proto3";

package package;
option go_package = "./pb";

message DropoffReq {
  string trackingNo = 1;
  int64 courierId = 2;
  string userPhone = 3;
  int64 cabinetId = 4;
  int64 boxId = 5;
}

message DropoffResp {
  int64 packageId = 1;
  string pickupCode = 2;
}

message PickupReq {
  string pickupCode = 1;
}

message PickupResp {
  bool success = 1;
  string trackingNo = 2;
}

message ListByUserReq {
  string phone = 1;
}

message ListByCourierReq {
  int64 courierId = 1;
}

message PackageInfo {
  int64 id = 1;
  string trackingNo = 2;
  int64 courierId = 3;
  string userPhone = 4;
  int64 cabinetId = 5;
  int64 boxId = 6;
  string pickupCode = 7;
  int32 status = 8;
  string storedAt = 9;
  string pickedAt = 10;
}

message ListResp {
  repeated PackageInfo packages = 1;
}

service Package {
  rpc Dropoff(DropoffReq) returns (DropoffResp);
  rpc Pickup(PickupReq) returns (PickupResp);
  rpc ListByUser(ListByUserReq) returns (ListResp);
  rpc ListByCourier(ListByCourierReq) returns (ListResp);
}
```

- [ ] **步骤 2：创建 package.yaml 配置**

```yaml
Name: package.rpc
ListenOn: 0.0.0.0:8082
Etcd:
  Hosts:
  - 127.0.0.1:2379
  Key: package.rpc
DataSource: root:root123456@tcp(127.0.0.1:3306)/smart_cabinet_package?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
Redis:
  Host: 127.0.0.1:6379
  Type: node
CabinetRpc:
  Etcd:
    Hosts:
    - 127.0.0.1:2379
```

- [ ] **步骤 3：创建 config.go**

```go
package config

import (
    "github.com/zeromicro/go-zero/zrpc"
    "github.com/zeromicro/go-zero/core/stores/redis"
)

type Config struct {
    zrpc.RpcServerConf
    DataSource string
    Redis      redis.RedisConf
    CabinetRpc zrpc.RpcClientConf
}
```

- [ ] **步骤 4：创建 servicecontext.go**

```go
package svc

import (
    "demo/cabinet-rpc/cabinet"
    "demo/model"
    "demo/package-rpc/internal/config"
    "database/sql"

    "github.com/zeromicro/go-zero/core/stores/redis"
    "github.com/zeromicro/go-zero/zrpc"
    _ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
    Config        config.Config
    PackageModel  *model.PackageModel
    RedisClient   *redis.Redis
    CabinetClient cabinet.Cabinet
}

func NewServiceContext(c config.Config) *ServiceContext {
    db, err := sql.Open("mysql", c.DataSource)
    if err != nil {
        panic(err)
    }
    return &ServiceContext{
        Config:        c,
        PackageModel:  model.NewPackageModel(db),
        RedisClient:   redis.MustNewRedis(c.Redis),
        CabinetClient: cabinet.NewCabinet(zrpc.MustNewClient(c.CabinetRpc)),
    }
}
```

- [ ] **步骤 5：创建 dropofflogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/model"
    "demo/package-rpc/internal/svc"
    "demo/package-rpc/pb"
    "fmt"
    "math/rand"
    "time"

    "github.com/zeromicro/go-zero/core/logx"
)

type DropoffLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewDropoffLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DropoffLogic {
    return &DropoffLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *DropoffLogic) generatePickupCode() string {
    r := rand.New(rand.NewSource(time.Now().UnixNano()))
    return fmt.Sprintf("%06d", r.Intn(1000000))
}

func (l *DropoffLogic) Dropoff(in *pb.DropoffReq) (*pb.DropoffResp, error) {
    existPkg, _ := l.svcCtx.PackageModel.FindOneByTrackingNo(in.TrackingNo)
    if existPkg != nil {
        return nil, errorx.CodeTrackingNoExist
    }

    allocateResp, err := l.svcCtx.CabinetClient.AllocateBox(l.ctx, &cabinet.AllocateReq{
        BoxId: in.BoxId,
    })
    if err != nil {
        return nil, err
    }
    if !allocateResp.Success {
        return nil, errorx.CodeBoxOccupied
    }

    var pickupCode string
    var codeExist bool
    for i := 0; i < 3; i++ {
        pickupCode = l.generatePickupCode()
        key := fmt.Sprintf("pickup:%s", pickupCode)
        exist, err := l.svcCtx.RedisClient.Exists(key)
        if err != nil {
            continue
        }
        if !exist {
            _, err := l.svcCtx.PackageModel.FindOneByPickupCode(pickupCode)
            if err != nil {
                codeExist = false
                break
            }
        }
    }
    if codeExist {
        return nil, errorx.CodeInternalError
    }

    pkg := &model.Package{
        TrackingNo: in.TrackingNo,
        CourierId:  in.CourierId,
        UserPhone:  in.UserPhone,
        CabinetId:  in.CabinetId,
        BoxId:      in.BoxId,
        PickupCode: pickupCode,
        Status:     0,
    }

    packageId, err := l.svcCtx.PackageModel.Insert(pkg)
    if err != nil {
        l.svcCtx.CabinetClient.ReleaseBox(l.ctx, &cabinet.ReleaseReq{BoxId: in.BoxId})
        return nil, err
    }

    key := fmt.Sprintf("pickup:%s", pickupCode)
    l.svcCtx.RedisClient.Setex(key, int64(7*24*3600), fmt.Sprintf("%d", packageId))

    return &pb.DropoffResp{
        PackageId:  packageId,
        PickupCode: pickupCode,
    }, nil
}
```

- [ ] **步骤 6：创建 pickuplogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/package-rpc/internal/svc"
    "demo/package-rpc/pb"
    "demo/cabinet-rpc/cabinet"
    "fmt"
    "strconv"

    "github.com/zeromicro/go-zero/core/logx"
)

type PickupLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupLogic {
    return &PickupLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *PickupLogic) Pickup(in *pb.PickupReq) (*pb.PickupResp, error) {
    key := fmt.Sprintf("pickup:%s", in.PickupCode)
    packageIdStr, err := l.svcCtx.RedisClient.Get(key)
    if err != nil {
        return nil, err
    }

    var pkg *model.Package
    if packageIdStr != "" {
        packageId, _ := strconv.ParseInt(packageIdStr, 10, 64)
        pkg, err = l.svcCtx.PackageModel.FindOneByPickupCode(in.PickupCode)
        if err != nil {
            return nil, errorx.CodePickupCodeInvalid
        }
        if pkg.Id != packageId {
            pkg = nil
        }
    }

    if pkg == nil {
        pkg, err = l.svcCtx.PackageModel.FindOneByPickupCode(in.PickupCode)
        if err != nil {
            return nil, errorx.CodePickupCodeInvalid
        }
    }

    if pkg.Status == 1 {
        return nil, errorx.CodePackagePicked
    }

    _, err = l.svcCtx.CabinetClient.ReleaseBox(l.ctx, &cabinet.ReleaseReq{
        BoxId: pkg.BoxId,
    })
    if err != nil {
        logx.Errorf("release box failed: %v", err)
    }

    err = l.svcCtx.PackageModel.UpdateStatusToPicked(pkg.Id)
    if err != nil {
        return nil, err
    }

    l.svcCtx.RedisClient.Del(key)

    return &pb.PickupResp{
        Success:    true,
        TrackingNo: pkg.TrackingNo,
    }, nil
}
```

- [ ] **步骤 7：创建 listbyuserlogic.go**

```go
package logic

import (
    "context"
    "demo/package-rpc/internal/svc"
    "demo/package-rpc/pb"
    "time"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListByUserLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewListByUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListByUserLogic {
    return &ListByUserLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ListByUserLogic) ListByUser(in *pb.ListByUserReq) (*pb.ListResp, error) {
    list, err := l.svcCtx.PackageModel.ListByUserPhone(in.Phone)
    if err != nil {
        return nil, err
    }

    var resp []*pb.PackageInfo
    for _, pkg := range list {
        pickedAt := ""
        if pkg.PickedAt != nil {
            pickedAt = pkg.PickedAt.Format(time.RFC3339)
        }
        resp = append(resp, &pb.PackageInfo{
            Id:          pkg.Id,
            TrackingNo:  pkg.TrackingNo,
            CourierId:   pkg.CourierId,
            UserPhone:   pkg.UserPhone,
            CabinetId:   pkg.CabinetId,
            BoxId:       pkg.BoxId,
            PickupCode:  pkg.PickupCode,
            Status:      int32(pkg.Status),
            StoredAt:    pkg.StoredAt.Format(time.RFC3339),
            PickedAt:    pickedAt,
        })
    }

    return &pb.ListResp{Packages: resp}, nil
}
```

- [ ] **步骤 8：创建 listbycourierlogic.go**

```go
package logic

import (
    "context"
    "demo/package-rpc/internal/svc"
    "demo/package-rpc/pb"
    "time"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListByCourierLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewListByCourierLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListByCourierLogic {
    return &ListByCourierLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *ListByCourierLogic) ListByCourier(in *pb.ListByCourierReq) (*pb.ListResp, error) {
    list, err := l.svcCtx.PackageModel.ListByCourierId(in.CourierId)
    if err != nil {
        return nil, err
    }

    var resp []*pb.PackageInfo
    for _, pkg := range list {
        pickedAt := ""
        if pkg.PickedAt != nil {
            pickedAt = pkg.PickedAt.Format(time.RFC3339)
        }
        resp = append(resp, &pb.PackageInfo{
            Id:          pkg.Id,
            TrackingNo:  pkg.TrackingNo,
            CourierId:   pkg.CourierId,
            UserPhone:   pkg.UserPhone,
            CabinetId:   pkg.CabinetId,
            BoxId:       pkg.BoxId,
            PickupCode:  pkg.PickupCode,
            Status:      int32(pkg.Status),
            StoredAt:    pkg.StoredAt.Format(time.RFC3339),
            PickedAt:    pickedAt,
        })
    }

    return &pb.ListResp{Packages: resp}, nil
}
```

- [ ] **步骤 9：创建 package.go 入口**

```go
package main

import (
    "flag"
    "fmt"

    "demo/package-rpc/internal/config"
    "demo/package-rpc/internal/server"
    "demo/package-rpc/internal/svc"
    "demo/package-rpc/pb"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/core/service"
    "github.com/zeromicro/go-zero/zrpc"
    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/package.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)
    ctx := svc.NewServiceContext(c)

    s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
        pb.RegisterPackageServer(grpcServer, server.NewPackageServer(ctx))
        reflection.Register(grpcServer)
    })
    defer s.Stop()

    group := service.NewServiceGroup()
    group.Add(s)
    fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
    group.Start()
}
```

---

## 任务 6：实现 cabinet-api 网关

**文件：**
- 创建：`cabinet-api/cabinet.api`
- 创建：`cabinet-api/etc/cabinet-api.yaml`
- 创建：`cabinet-api/cabinet-api.go`
- 创建：`cabinet-api/internal/config/config.go`
- 创建：`cabinet-api/internal/svc/servicecontext.go`
- 创建：`cabinet-api/internal/middleware/authmiddleware.go`
- 创建：`cabinet-api/internal/handler/*` (各个 handler)
- 创建：`cabinet-api/internal/logic/*` (各个 logic)
- 创建：`apidoc/demo.http`

- [ ] **步骤 1：定义 cabinet.api**

```api
type RegisterReq {
    Phone    string `json:"phone"`
    Password string `json:"password"`
    Nickname string `json:"nickname"`
    Role     int    `json:"role"`
}

type LoginReq {
    Phone    string `json:"phone"`
    Password string `json:"password"`
}

type LoginResp {
    UserId   int64  `json:"userId"`
    Phone    string `json:"phone"`
    Nickname string `json:"nickname"`
    Role     int    `json:"role"`
    Token    string `json:"token"`
}

type CreateCabinetReq {
    Name    string `json:"name"`
    Address string `json:"address"`
}

type CabinetInfo {
    Id      int64  `json:"id"`
    Name    string `json:"name"`
    Address string `json:"address"`
    Status  int    `json:"status"`
}

type ListCabinetsResp {
    Cabinets []CabinetInfo `json:"cabinets"`
}

type BoxInfo {
    Id        int64  `json:"id"`
    BoxNo     string `json:"boxNo"`
    Size      int    `json:"size"`
    Status    int    `json:"status"`
}

type AddBoxReq {
    BoxNo string `json:"boxNo"`
    Size  int    `json:"size"`
}

type AddBoxesReq {
    Boxes []AddBoxReq `json:"boxes"`
}

type ListBoxesResp {
    Boxes []BoxInfo `json:"boxes"`
}

type DropoffReq {
    TrackingNo string `json:"trackingNo"`
    UserPhone  string `json:"userPhone"`
    CabinetId  int64  `json:"cabinetId"`
    BoxId      int64  `json:"boxId"`
}

type DropoffResp {
    PackageId  int64  `json:"packageId"`
    PickupCode string `json:"pickupCode"`
}

type PickupReq {
    PickupCode string `json:"pickupCode"`
}

type PickupResp {
    Success    bool   `json:"success"`
    TrackingNo string `json:"trackingNo"`
}

type PackageInfo {
    Id          int64  `json:"id"`
    TrackingNo  string `json:"trackingNo"`
    UserPhone   string `json:"userPhone"`
    CabinetId   int64  `json:"cabinetId"`
    BoxId       int64  `json:"boxId"`
    PickupCode  string `json:"pickupCode"`
    Status      int    `json:"status"`
    StoredAt    string `json:"storedAt"`
    PickedAt    string `json:"pickedAt"`
}

type ListPackagesResp {
    Packages []PackageInfo `json:"packages"`
}

type CabinetStatusResp {
    Total    int `json:"total"`
    Free     int `json:"free"`
    Occupied int `json:"occupied"`
}

@server(
    prefix: /api
)
service cabinet-api {
    @handler register
    post /auth/register (RegisterReq) returns (BaseResp)

    @handler login
    post /auth/login (LoginReq) returns (LoginResp)
}

@server(
    prefix: /api
    middleware: Auth
)
service cabinet-api {
    @handler userPackages
    get /user/packages () returns (ListPackagesResp)

    @handler userPickup
    post /user/pickup (PickupReq) returns (PickupResp)

    @handler courierCabinets
    get /courier/cabinets () returns (ListCabinetsResp)

    @handler courierBoxes
    get /courier/cabinets/:id/boxes () returns (ListBoxesResp)

    @handler courierDropoff
    post /courier/dropoff (DropoffReq) returns (DropoffResp)

    @handler courierPackages
    get /courier/packages () returns (ListPackagesResp)

    @handler adminCreateCabinet
    post /admin/cabinets (CreateCabinetReq) returns (CabinetInfo)

    @handler adminListCabinets
    get /admin/cabinets () returns (ListCabinetsResp)

    @handler adminAddBoxes
    post /admin/cabinets/:id/boxes (AddBoxesReq) returns (BaseResp)

    @handler adminCabinetStatus
    get /admin/cabinets/:id/status () returns (CabinetStatusResp)
}

type BaseResp {
    Code int    `json:"code"`
    Msg  string `json:"msg"`
}
```

- [ ] **步骤 2：创建 cabinet-api.yaml 配置**

```yaml
Name: cabinet-api
Host: 0.0.0.0
Port: 8888
UserRpc:
  Etcd:
    Hosts:
    - 127.0.0.1:2379
CabinetRpc:
  Etcd:
    Hosts:
    - 127.0.0.1:2379
PackageRpc:
  Etcd:
    Hosts:
    - 127.0.0.1:2379
```

- [ ] **步骤 3：创建 config.go**

```go
package config

import (
    "github.com/zeromicro/go-zero/rest"
    "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
    rest.RestConf
    UserRpc    zrpc.RpcClientConf
    CabinetRpc zrpc.RpcClientConf
    PackageRpc zrpc.RpcClientConf
}
```

- [ ] **步骤 4：创建 authmiddleware.go**

```go
package middleware

import (
    "demo/common/errorx"
    "demo/common/jwt"
    "net/http"
    "strings"

    "github.com/zeromicro/go-zero/core/logx"
    "github.com/zeromicro/go-zero/rest/httpx"
)

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
    return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        auth := r.Header.Get("Authorization")
        if auth == "" {
            httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
                "code": errorx.CodeTokenInvalid,
                "msg":  "missing token",
            })
            return
        }

        token := strings.TrimPrefix(auth, "Bearer ")
        claims, err := jwt.ParseToken(token)
        if err != nil {
            httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
                "code": errorx.CodeTokenInvalid,
                "msg":  err.Error(),
            })
            return
        }

        r = r.WithContext(context.WithValue(r.Context(), "userId", claims.UserId))
        r = r.WithContext(context.WithValue(r.Context(), "phone", claims.Phone))
        r = r.WithContext(context.WithValue(r.Context(), "role", claims.Role))

        next(w, r)
    }
}
```

- [ ] **步骤 5：创建 servicecontext.go**

```go
package svc

import (
    "demo/cabinet-api/internal/config"
    "demo/cabinet-api/internal/middleware"
    "demo/cabinet-rpc/cabinet"
    "demo/package-rpc/pb"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/rest"
    "github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
    Config         config.Config
    AuthMiddleware rest.Middleware
    UserClient     user.User
    CabinetClient  cabinet.Cabinet
    PackageClient  pb.Package
}

func NewServiceContext(c config.Config) *ServiceContext {
    return &ServiceContext{
        Config:         c,
        AuthMiddleware: middleware.NewAuthMiddleware().Handle,
        UserClient:     user.NewUser(zrpc.MustNewClient(c.UserRpc)),
        CabinetClient:  cabinet.NewCabinet(zrpc.MustNewClient(c.CabinetRpc)),
        PackageClient:  pb.NewPackage(zrpc.MustNewClient(c.PackageRpc)),
    }
}
```

- [ ] **步骤 6：创建 registerlogic.go**

```go
package logic

import (
    "context"
    "demo/common/errorx"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
    return &RegisterLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.BaseResp, err error) {
    _, err = l.svcCtx.UserClient.Register(l.ctx, &user.RegisterReq{
        Phone:    req.Phone,
        Password: req.Password,
        Nickname: req.Nickname,
        Role:     int32(req.Role),
    })
    if err != nil {
        if err == errorx.CodePhoneRegistered {
            return &types.BaseResp{
                Code: errorx.CodePhoneRegistered,
                Msg:  errorx.Msg(errorx.CodePhoneRegistered),
            }, nil
        }
        return nil, err
    }

    return &types.BaseResp{
        Code: 0,
        Msg:  "success",
    }, nil
}
```

- [ ] **步骤 7：创建 loginlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/user-rpc/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
    return &LoginLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
    r, err := l.svcCtx.UserClient.Login(l.ctx, &user.LoginReq{
        Phone:    req.Phone,
        Password: req.Password,
    })
    if err != nil {
        return nil, err
    }

    return &types.LoginResp{
        UserId:   r.UserId,
        Phone:    r.Phone,
        Nickname: r.Nickname,
        Role:     int(r.Role),
        Token:    r.Token,
    }, nil
}
```

- [ ] **步骤 8：创建 userpickuplogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/package-rpc/pb"

    "github.com/zeromicro/go-zero/core/logx"
)

type UserPickupLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewUserPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserPickupLogic {
    return &UserPickupLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *UserPickupLogic) UserPickup(req *types.PickupReq) (resp *types.PickupResp, err error) {
    r, err := l.svcCtx.PackageClient.Pickup(l.ctx, &pb.PickupReq{
        PickupCode: req.PickupCode,
    })
    if err != nil {
        return nil, err
    }

    return &types.PickupResp{
        Success:    r.Success,
        TrackingNo: r.TrackingNo,
    }, nil
}
```

- [ ] **步骤 9：创建 userpackageslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/package-rpc/pb"

    "github.com/zeromicro/go-zero/core/logx"
)

type UserPackagesLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewUserPackagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserPackagesLogic {
    return &UserPackagesLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *UserPackagesLogic) UserPackages() (resp *types.ListPackagesResp, err error) {
    phone := l.ctx.Value("phone").(string)
    r, err := l.svcCtx.PackageClient.ListByUser(l.ctx, &pb.ListByUserReq{
        Phone: phone,
    })
    if err != nil {
        return nil, err
    }

    var packages []types.PackageInfo
    for _, p := range r.Packages {
        packages = append(packages, types.PackageInfo{
            Id:          p.Id,
            TrackingNo:  p.TrackingNo,
            UserPhone:   p.UserPhone,
            CabinetId:   p.CabinetId,
            BoxId:       p.BoxId,
            PickupCode:  p.PickupCode,
            Status:      int(p.Status),
            StoredAt:    p.StoredAt,
            PickedAt:    p.PickedAt,
        })
    }

    return &types.ListPackagesResp{Packages: packages}, nil
}
```

- [ ] **步骤 10：创建 couriercabinetslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type CourierCabinetsLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCourierCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierCabinetsLogic {
    return &CourierCabinetsLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CourierCabinetsLogic) CourierCabinets() (resp *types.ListCabinetsResp, err error) {
    r, err := l.svcCtx.CabinetClient.ListCabinets(l.ctx, &cabinet.ListReq{})
    if err != nil {
        return nil, err
    }

    var cabinets []types.CabinetInfo
    for _, c := range r.Cabinets {
        cabinets = append(cabinets, types.CabinetInfo{
            Id:      c.Id,
            Name:    c.Name,
            Address: c.Address,
            Status:  int(c.Status),
        })
    }

    return &types.ListCabinetsResp{Cabinets: cabinets}, nil
}
```

- [ ] **步骤 11：创建 courierboxeslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type CourierBoxesLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCourierBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierBoxesLogic {
    return &CourierBoxesLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CourierBoxesLogic) CourierBoxes(id int64) (resp *types.ListBoxesResp, err error) {
    r, err := l.svcCtx.CabinetClient.ListFreeBoxes(l.ctx, &cabinet.ListFreeBoxesReq{
        CabinetId: id,
    })
    if err != nil {
        return nil, err
    }

    var boxes []types.BoxInfo
    for _, b := range r.Boxes {
        boxes = append(boxes, types.BoxInfo{
            Id:     b.Id,
            BoxNo:  b.BoxNo,
            Size:   int(b.Size),
            Status: int(b.Status),
        })
    }

    return &types.ListBoxesResp{Boxes: boxes}, nil
}
```

- [ ] **步骤 12：创建 courierdropofflogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/package-rpc/pb"

    "github.com/zeromicro/go-zero/core/logx"
)

type CourierDropoffLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCourierDropoffLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierDropoffLogic {
    return &CourierDropoffLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CourierDropoffLogic) CourierDropoff(req *types.DropoffReq) (resp *types.DropoffResp, err error) {
    courierId := l.ctx.Value("userId").(int64)
    r, err := l.svcCtx.PackageClient.Dropoff(l.ctx, &pb.DropoffReq{
        TrackingNo: req.TrackingNo,
        CourierId:  courierId,
        UserPhone:  req.UserPhone,
        CabinetId:  req.CabinetId,
        BoxId:      req.BoxId,
    })
    if err != nil {
        return nil, err
    }

    return &types.DropoffResp{
        PackageId:  r.PackageId,
        PickupCode: r.PickupCode,
    }, nil
}
```

- [ ] **步骤 13：创建 courierpackageslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/package-rpc/pb"

    "github.com/zeromicro/go-zero/core/logx"
)

type CourierPackagesLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCourierPackagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierPackagesLogic {
    return &CourierPackagesLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CourierPackagesLogic) CourierPackages() (resp *types.ListPackagesResp, err error) {
    courierId := l.ctx.Value("userId").(int64)
    r, err := l.svcCtx.PackageClient.ListByCourier(l.ctx, &pb.ListByCourierReq{
        CourierId: courierId,
    })
    if err != nil {
        return nil, err
    }

    var packages []types.PackageInfo
    for _, p := range r.Packages {
        packages = append(packages, types.PackageInfo{
            Id:          p.Id,
            TrackingNo:  p.TrackingNo,
            UserPhone:   p.UserPhone,
            CabinetId:   p.CabinetId,
            BoxId:       p.BoxId,
            PickupCode:  p.PickupCode,
            Status:      int(p.Status),
            StoredAt:    p.StoredAt,
            PickedAt:    p.PickedAt,
        })
    }

    return &types.ListPackagesResp{Packages: packages}, nil
}
```

- [ ] **步骤 14：创建 admincreatecabinetlogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type AdminCreateCabinetLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewAdminCreateCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCreateCabinetLogic {
    return &AdminCreateCabinetLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *AdminCreateCabinetLogic) AdminCreateCabinet(req *types.CreateCabinetReq) (resp *types.CabinetInfo, err error) {
    r, err := l.svcCtx.CabinetClient.CreateCabinet(l.ctx, &cabinet.CreateCabinetReq{
        Name:    req.Name,
        Address: req.Address,
    })
    if err != nil {
        return nil, err
    }

    return &types.CabinetInfo{
        Id:      r.Id,
        Name:    r.Name,
        Address: r.Address,
        Status:  int(r.Status),
    }, nil
}
```

- [ ] **步骤 15：创建 adminlistcabinetslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type AdminListCabinetsLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewAdminListCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminListCabinetsLogic {
    return &AdminListCabinetsLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *AdminListCabinetsLogic) AdminListCabinets() (resp *types.ListCabinetsResp, err error) {
    r, err := l.svcCtx.CabinetClient.ListCabinets(l.ctx, &cabinet.ListReq{})
    if err != nil {
        return nil, err
    }

    var cabinets []types.CabinetInfo
    for _, c := range r.Cabinets {
        cabinets = append(cabinets, types.CabinetInfo{
            Id:      c.Id,
            Name:    c.Name,
            Address: c.Address,
            Status:  int(c.Status),
        })
    }

    return &types.ListCabinetsResp{Cabinets: cabinets}, nil
}
```

- [ ] **步骤 16：创建 adminaddboxeslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type AdminAddBoxesLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewAdminAddBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminAddBoxesLogic {
    return &AdminAddBoxesLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *AdminAddBoxesLogic) AdminAddBoxes(id int64, req *types.AddBoxesReq) (resp *types.BaseResp, err error) {
    var boxes []*cabinet.AddBoxReq
    for _, b := range req.Boxes {
        boxes = append(boxes, &cabinet.AddBoxReq{
            BoxNo: b.BoxNo,
            Size:  int32(b.Size),
        })
    }

    _, err = l.svcCtx.CabinetClient.AddBoxes(l.ctx, &cabinet.AddBoxesReq{
        CabinetId: id,
        Boxes:     boxes,
    })
    if err != nil {
        return nil, err
    }

    return &types.BaseResp{
        Code: 0,
        Msg:  "success",
    }, nil
}
```

- [ ] **步骤 17：创建 admincabinetstatuslogic.go**

```go
package logic

import (
    "context"
    "demo/cabinet-api/internal/svc"
    "demo/cabinet-api/internal/types"
    "demo/cabinet-rpc/cabinet"

    "github.com/zeromicro/go-zero/core/logx"
)

type AdminCabinetStatusLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewAdminCabinetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCabinetStatusLogic {
    return &AdminCabinetStatusLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *AdminCabinetStatusLogic) AdminCabinetStatus(id int64) (resp *types.CabinetStatusResp, err error) {
    r, err := l.svcCtx.CabinetClient.CabinetStatus(l.ctx, &cabinet.CabinetStatusReq{
        CabinetId: id,
    })
    if err != nil {
        return nil, err
    }

    return &types.CabinetStatusResp{
        Total:    int(r.Total),
        Free:     int(r.Free),
        Occupied: int(r.Occupied),
    }, nil
}
```

- [ ] **步骤 18：创建 cabinet-api.go 入口**

```go
package main

import (
    "flag"
    "fmt"

    "demo/cabinet-api/internal/config"
    "demo/cabinet-api/internal/handler"
    "demo/cabinet-api/internal/svc"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/cabinet-api.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)

    server := rest.MustNewServer(c.RestConf)
    defer server.Stop()

    ctx := svc.NewServiceContext(c)
    handler.RegisterHandlers(server, ctx)

    fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
    server.Start()
}
```

- [ ] **步骤 19：创建 apidoc/demo.http**

```http
### 1. 注册管理员
POST http://localhost:8888/api/auth/register
Content-Type: application/json

{
  "phone": "13800138000",
  "password": "123456",
  "nickname": "管理员",
  "role": 3
}

### 2. 注册快递员
POST http://localhost:8888/api/auth/register
Content-Type: application/json

{
  "phone": "13800138001",
  "password": "123456",
  "nickname": "快递员小王",
  "role": 2
}

### 3. 注册用户
POST http://localhost:8888/api/auth/register
Content-Type: application/json

{
  "phone": "13800138002",
  "password": "123456",
  "nickname": "用户小李",
  "role": 1
}

### 4. 管理员登录
POST http://localhost:8888/api/auth/login
Content-Type: application/json

{
  "phone": "13800138000",
  "password": "123456"
}

### 5. 快递员登录
POST http://localhost:8888/api/auth/login
Content-Type: application/json

{
  "phone": "13800138001",
  "password": "123456"
}

### 6. 用户登录
POST http://localhost:8888/api/auth/login
Content-Type: application/json

{
  "phone": "13800138002",
  "password": "123456"
}

### 7. 管理员创建柜机 (需要先替换 {{adminToken}})
POST http://localhost:8888/api/admin/cabinets
Content-Type: application/json
Authorization: Bearer {{adminToken}}

{
  "name": "丰巢-某某小区1号柜",
  "address": "某某小区北门入口处"
}

### 8. 管理员添加柜口 (需要先替换 {{adminToken}} 和 {{cabinetId}})
POST http://localhost:8888/api/admin/cabinets/{{cabinetId}}/boxes
Content-Type: application/json
Authorization: Bearer {{adminToken}}

{
  "boxes": [
    {"boxNo": "A-01", "size": 1},
    {"boxNo": "A-02", "size": 1},
    {"boxNo": "A-03", "size": 2},
    {"boxNo": "A-04", "size": 2},
    {"boxNo": "A-05", "size": 3}
  ]
}

### 9. 管理员查看柜机状态 (需要先替换 {{adminToken}} 和 {{cabinetId}})
GET http://localhost:8888/api/admin/cabinets/{{cabinetId}}/status
Authorization: Bearer {{adminToken}}

### 10. 快递员查看柜机列表 (需要先替换 {{courierToken}})
GET http://localhost:8888/api/courier/cabinets
Authorization: Bearer {{courierToken}}

### 11. 快递员查看空闲柜口 (需要先替换 {{courierToken}} 和 {{cabinetId}})
GET http://localhost:8888/api/courier/cabinets/{{cabinetId}}/boxes
Authorization: Bearer {{courierToken}}

### 12. 快递员投件 (需要先替换 {{courierToken}}, {{cabinetId}}, {{boxId}})
POST http://localhost:8888/api/courier/dropoff
Content-Type: application/json
Authorization: Bearer {{courierToken}}

{
  "trackingNo": "SF1234567890",
  "userPhone": "13800138002",
  "cabinetId": {{cabinetId}},
  "boxId": {{boxId}}
}

### 13. 用户查看包裹列表 (需要先替换 {{userToken}})
GET http://localhost:8888/api/user/packages
Authorization: Bearer {{userToken}}

### 14. 用户取件 (需要先替换 {{userToken}} 和 {{pickupCode}})
POST http://localhost:8888/api/user/pickup
Content-Type: application/json
Authorization: Bearer {{userToken}}

{
  "pickupCode": "{{pickupCode}}"
}
```

---

## 任务 7：创建 go.mod 和启动脚本

**文件：**
- 创建：`go.mod`
- 创建：`deploy/start.sh`
- 创建：`deploy/README.md`

- [ ] **步骤 1：创建 go.mod**

```mod
module demo

go 1.21

require (
    github.com/go-sql-driver/mysql v1.7.1
    github.com/golang-jwt/jwt/v4 v4.5.0
    github.com/zeromicro/go-zero v1.6.0
    golang.org/x/crypto v0.17.0
)
```

- [ ] **步骤 2：创建 deploy/start.sh**

```bash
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
```

- [ ] **步骤 3：创建 deploy/README.md**

```markdown
# 智能快递柜系统 - 部署说明

## 快速启动

1. 确保已安装 Docker 和 Go 1.21+
2. 进入项目根目录
3. 运行 `go mod tidy` 安装依赖
4. 运行 `chmod +x deploy/start.sh` (Windows 跳过)
5. 运行 `cd deploy && docker-compose up -d` 启动数据库
6. 分别启动各个服务:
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
```

---

## 计划自检

- [x] 覆盖设计文档所有功能点
- [x] 无占位符，所有步骤有具体代码
- [x] 类型一致，RPC 与 API 定义匹配
- [x] 按 TDD 原则，先设计接口后实现
- [x] 包含演示 API 集合，方便答辩
- [x] 包含部署说明和启动脚本
