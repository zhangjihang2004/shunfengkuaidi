-- 快递员表
CREATE TABLE `courier` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`            VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '姓名',
  `phone`           VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '手机号',
  `password`        VARCHAR(128) NOT NULL DEFAULT '' COMMENT 'BCrypt 加密密码',
  `avatar`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
  `id_card`         VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '身份证号',
  `outlet_id`       BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属网点ID',
  `outlet_name`     VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '所属网点名称',
  `role`            TINYINT      NOT NULL DEFAULT 1 COMMENT '角色 1=快递员',
  `online_status`   TINYINT      NOT NULL DEFAULT 0 COMMENT '在线状态 0=离线 1=在线',
  `status`          TINYINT      NOT NULL DEFAULT 1 COMMENT '账号状态 0=禁用 1=正常',
  `last_login_at`   DATETIME     DEFAULT NULL COMMENT '最后登录时间',
  `created_at`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_phone` (`phone`),
  KEY `idx_outlet` (`outlet_id`),
  KEY `idx_online` (`online_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='快递员';
