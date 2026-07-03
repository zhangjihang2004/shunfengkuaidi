-- 智能快递柜系统 - 数据库初始化脚本
-- 请在你的 MySQL 上执行此脚本

-- 创建数据库
CREATE DATABASE IF NOT EXISTS smart_cabinet_user CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS smart_cabinet_cabinet CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS smart_cabinet_package CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 用户数据库
USE smart_cabinet_user;
CREATE TABLE IF NOT EXISTS users (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  phone       VARCHAR(20)  NOT NULL UNIQUE,
  password    VARCHAR(100) NOT NULL,
  nickname    VARCHAR(50)  NOT NULL DEFAULT '',
  role        TINYINT      NOT NULL COMMENT '1=user 2=courier 3=admin',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 柜机数据库
USE smart_cabinet_cabinet;
CREATE TABLE IF NOT EXISTS cabinets (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(50) NOT NULL,
  address     VARCHAR(200) NOT NULL,
  status      TINYINT      NOT NULL DEFAULT 1 COMMENT '1=normal 0=disabled',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS boxes (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  cabinet_id  BIGINT      NOT NULL,
  box_no      VARCHAR(20) NOT NULL,
  size        TINYINT     NOT NULL COMMENT '1=small 2=medium 3=large',
  status      TINYINT     NOT NULL DEFAULT 0 COMMENT '0=free 1=occupied 2=broken',
  UNIQUE KEY uk_cabinet_box (cabinet_id, box_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 包裹数据库
USE smart_cabinet_package;
CREATE TABLE IF NOT EXISTS packages (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  tracking_no VARCHAR(50) NOT NULL UNIQUE,
  courier_id  BIGINT      NOT NULL,
  user_phone  VARCHAR(20) NOT NULL,
  cabinet_id  BIGINT      NOT NULL,
  box_id      BIGINT      NOT NULL,
  pickup_code VARCHAR(10) NOT NULL,
  status      TINYINT     NOT NULL DEFAULT 0 COMMENT '0=stored 1=picked 2=returned',
  stored_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  picked_at   DATETIME NULL,
  INDEX idx_user_phone (user_phone),
  INDEX idx_pickup_code (pickup_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
