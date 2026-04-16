ALTER TABLE `sys_user`
    ADD COLUMN `email_verified_at` datetime NULL COMMENT '邮箱验证时间' AFTER `email`,
    ADD COLUMN `phone_verified_at` datetime NULL COMMENT '手机验证时间' AFTER `phone`,
    ADD COLUMN `activated_at` datetime NULL COMMENT '账号激活时间' AFTER `status`,
    ADD COLUMN `activation_required` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否需要激活 0否 1是' AFTER `activated_at`,
    ADD COLUMN `password_updated_at` datetime NULL COMMENT '密码最近更新时间' AFTER `password`,
    ADD COLUMN `mfa_enabled` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用二次验证 0否 1是' AFTER `activation_required`,
    ADD COLUMN `last_login_at` datetime NULL COMMENT '最近登录时间' AFTER `mfa_enabled`,
    ADD COLUMN `last_login_method` varchar(32) NULL COMMENT '最近登录方式' AFTER `last_login_at`,
    ADD COLUMN `register_source` varchar(64) NULL COMMENT '注册来源' AFTER `last_login_method`,
    ADD COLUMN `bio` varchar(500) NULL COMMENT '个人简介' AFTER `avatar`;

ALTER TABLE `sys_user`
    ADD UNIQUE INDEX `uk_sys_user_type_username` (`type`, `username`),
    ADD UNIQUE INDEX `uk_sys_user_type_phone` (`type`, `phone`),
    ADD UNIQUE INDEX `uk_sys_user_type_email` (`type`, `email`);

DROP TABLE IF EXISTS `sys_user_social`;
CREATE TABLE `sys_user_social`
(
    `id`            varchar(32)  NOT NULL COMMENT '主键ID',
    `user_id`       varchar(32)  NOT NULL COMMENT '用户ID',
    `provider_key`  varchar(64)  NOT NULL COMMENT '提供商标识',
    `provider_type` varchar(32)  NOT NULL COMMENT '提供商类型 oauth2/miniapp/platform',
    `app_id`        varchar(128) NOT NULL DEFAULT '' COMMENT '应用标识',
    `subject`       varchar(255) NOT NULL COMMENT '稳定主体标识',
    `open_id`       varchar(255)          DEFAULT NULL COMMENT '开放ID',
    `union_id`      varchar(255)          DEFAULT NULL COMMENT '联合ID',
    `nickname`      varchar(255)          DEFAULT NULL COMMENT '用户昵称',
    `avatar`        varchar(255)          DEFAULT NULL COMMENT '头像地址',
    `profile_json`  json                  DEFAULT NULL COMMENT '归一化用户信息',
    `claims_json`   json                  DEFAULT NULL COMMENT '已验证声明',
    `bound_at`      datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '绑定时间',
    `last_login_at` datetime              DEFAULT NULL COMMENT '最近登录时间',
    `status`        tinyint      NOT NULL DEFAULT 1 COMMENT '状态 0禁用 1启用',
    `created_at`    datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`    datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_provider_app_subject` (`provider_key`, `app_id`, `subject`),
    UNIQUE KEY `uk_user_provider_app` (`user_id`, `provider_key`, `app_id`),
    KEY `idx_user_social_user_status` (`user_id`, `status`),
    CONSTRAINT `fk_user_social_user_id` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`id`) ON DELETE CASCADE
) COMMENT='系统-用户社交绑定';

CREATE TABLE IF NOT EXISTS `sys_user_passkey`
(
    `id`               varchar(32)   NOT NULL COMMENT '主键ID',
    `user_id`          varchar(32)   NOT NULL COMMENT '用户ID',
    `credential_id`    varchar(512)  NOT NULL COMMENT '凭证ID(base64url)',
    `public_key`       text          NOT NULL COMMENT '公钥',
    `attestation_type` varchar(64)            DEFAULT NULL COMMENT '认证器声明类型',
    `aaguid`           varchar(64)            DEFAULT NULL COMMENT '认证器AAGUID',
    `sign_count`       bigint        NOT NULL DEFAULT 0 COMMENT '签名计数器',
    `transports_json`  json                  DEFAULT NULL COMMENT '传输方式',
    `device_type`      varchar(32)            DEFAULT NULL COMMENT '设备类型',
    `backup_eligible`  tinyint(1)   NOT NULL DEFAULT 0 COMMENT '是否可备份',
    `backup_state`     tinyint(1)   NOT NULL DEFAULT 0 COMMENT '是否已备份',
    `user_verification` varchar(32)           DEFAULT NULL COMMENT '用户验证级别',
    `display_name`     varchar(255)           DEFAULT NULL COMMENT '展示名称',
    `last_used_at`     datetime               DEFAULT NULL COMMENT '最近使用时间',
    `status`           tinyint       NOT NULL DEFAULT 1 COMMENT '状态 0禁用 1启用',
    `created_at`       datetime      NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`       datetime      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_passkey_credential_id` (`credential_id`),
    KEY `idx_user_passkey_user_status` (`user_id`, `status`),
    CONSTRAINT `fk_user_passkey_user_id` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`id`) ON DELETE CASCADE
) COMMENT='系统-用户通行密钥';

CREATE TABLE IF NOT EXISTS `sys_user_security`
(
    `id`                         varchar(32) NOT NULL COMMENT '主键ID',
    `user_id`                    varchar(32) NOT NULL COMMENT '用户ID',
    `totp_secret_encrypted`      text                 DEFAULT NULL COMMENT '加密后的TOTP密钥',
    `totp_issuer`                varchar(128)         DEFAULT NULL COMMENT 'TOTP发行方',
    `totp_label`                 varchar(255)         DEFAULT NULL COMMENT 'TOTP标签',
    `totp_verified_at`           datetime             DEFAULT NULL COMMENT 'TOTP启用确认时间',
    `preferred_stepup_method`    varchar(32)          DEFAULT NULL COMMENT '偏好的高敏验证方式',
    `last_stepup_at`             datetime             DEFAULT NULL COMMENT '最近高敏验证时间',
    `username_change_count`      int         NOT NULL DEFAULT 0 COMMENT '用户名修改次数',
    `username_changed_at`        datetime             DEFAULT NULL COMMENT '最近修改用户名时间',
    `username_cooldown_until`    datetime             DEFAULT NULL COMMENT '用户名下次可修改时间',
    `password_login_disabled`    tinyint(1)  NOT NULL DEFAULT 0 COMMENT '是否禁用密码登录 0否 1是',
    `password_login_disabled_at` datetime             DEFAULT NULL COMMENT '禁用密码登录时间',
    `account_closure_status`     varchar(32) NOT NULL DEFAULT 'none' COMMENT '账号注销状态',
    `account_closure_requested_at` datetime           DEFAULT NULL COMMENT '申请注销时间',
    `account_closure_effective_at` datetime           DEFAULT NULL COMMENT '注销生效时间',
    `account_closure_cancelled_at` datetime           DEFAULT NULL COMMENT '取消注销时间',
    `account_closure_reason`     varchar(500)         DEFAULT NULL COMMENT '注销原因',
    `security_flags_json`        json                 DEFAULT NULL COMMENT '安全标记',
    `created_at`                 datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`                 datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_security_user_id` (`user_id`),
    CONSTRAINT `fk_user_security_user_id` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`id`) ON DELETE CASCADE
) COMMENT='系统-用户安全设置';

CREATE TABLE IF NOT EXISTS `sys_user_recovery_code`
(
    `id`         varchar(32)  NOT NULL COMMENT '主键ID',
    `user_id`    varchar(32)  NOT NULL COMMENT '用户ID',
    `batch_no`   varchar(32)  NOT NULL COMMENT '批次号',
    `code_hash`  varchar(255) NOT NULL COMMENT '恢复码哈希',
    `used_at`    datetime              DEFAULT NULL COMMENT '使用时间',
    `status`     tinyint      NOT NULL DEFAULT 1 COMMENT '状态 0作废 1可用 2已使用',
    `created_at` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_user_recovery_code_user_status` (`user_id`, `status`),
    CONSTRAINT `fk_user_recovery_code_user_id` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`id`) ON DELETE CASCADE
) COMMENT='系统-用户恢复码';

CREATE TABLE IF NOT EXISTS `sys_verification_session`
(
    `id`                 varchar(32)  NOT NULL COMMENT '主键ID',
    `scene`              varchar(64)  NOT NULL COMMENT '场景',
    `category`           varchar(32)  NOT NULL COMMENT '类别 bot/proof/stepup/operation',
    `user_id`            varchar(32)           DEFAULT NULL COMMENT '用户ID',
    `subject_key`        varchar(255)          DEFAULT NULL COMMENT '主体键',
    `risk_level`         varchar(16)  NOT NULL DEFAULT 'LOW' COMMENT '风险等级',
    `methods_json`       json                  DEFAULT NULL COMMENT '候选验证方法',
    `state_json`         json                  DEFAULT NULL COMMENT '会话状态',
    `provider_key`       varchar(64)           DEFAULT NULL COMMENT '验证提供商',
    `request_ip`         varchar(64)           DEFAULT NULL COMMENT '请求IP',
    `device_fingerprint` varchar(255)          DEFAULT NULL COMMENT '设备指纹',
    `ua`                 varchar(512)          DEFAULT NULL COMMENT '客户端UA',
    `status`             varchar(32)  NOT NULL DEFAULT 'pending' COMMENT '状态',
    `expires_at`         datetime     NOT NULL COMMENT '过期时间',
    `verified_at`        datetime              DEFAULT NULL COMMENT '通过时间',
    `consumed_at`        datetime              DEFAULT NULL COMMENT '消费时间',
    `created_at`         datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`         datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_verification_session_scene_status` (`scene`, `status`),
    KEY `idx_verification_session_user_status` (`user_id`, `status`),
    KEY `idx_verification_session_expires_at` (`expires_at`)
) COMMENT='系统-验证会话';

CREATE TABLE IF NOT EXISTS `sys_verification_proof`
(
    `id`            varchar(32)  NOT NULL COMMENT '主键ID',
    `session_id`    varchar(32)  NOT NULL COMMENT '验证会话ID',
    `proof_type`    varchar(32)  NOT NULL COMMENT 'sms_code/email_code/email_link/social_state/recovery_ticket/passkey',
    `channel`       varchar(32)           DEFAULT NULL COMMENT '渠道 sms/email/social/passkey',
    `target`        varchar(255)          DEFAULT NULL COMMENT '目标主体',
    `target_hash`   varchar(255)          DEFAULT NULL COMMENT '目标摘要',
    `secret_hash`   varchar(255)          DEFAULT NULL COMMENT '密文摘要',
    `payload_json`  json                  DEFAULT NULL COMMENT '业务载荷',
    `send_count`    int          NOT NULL DEFAULT 0 COMMENT '发送次数',
    `fail_count`    int          NOT NULL DEFAULT 0 COMMENT '失败次数',
    `status`        varchar(32)  NOT NULL DEFAULT 'pending' COMMENT '状态',
    `expires_at`    datetime     NOT NULL COMMENT '过期时间',
    `used_at`       datetime              DEFAULT NULL COMMENT '使用时间',
    `created_at`    datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`    datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_verification_proof_session_status` (`session_id`, `status`),
    KEY `idx_verification_proof_target_hash` (`target_hash`),
    KEY `idx_verification_proof_expires_at` (`expires_at`),
    CONSTRAINT `fk_verification_proof_session_id` FOREIGN KEY (`session_id`) REFERENCES `sys_verification_session` (`id`) ON DELETE CASCADE
) COMMENT='系统-验证凭证';

CREATE TABLE IF NOT EXISTS `sys_notify_log`
(
    `id`                  varchar(32)  NOT NULL COMMENT '主键ID',
    `scene`               varchar(64)  NOT NULL COMMENT '场景',
    `channel`             varchar(16)  NOT NULL COMMENT '渠道 sms/email',
    `provider_key`        varchar(64)           DEFAULT NULL COMMENT '提供商标识',
    `template_code`       varchar(128)          DEFAULT NULL COMMENT '模板编码',
    `receiver`            varchar(255)          DEFAULT NULL COMMENT '接收方',
    `receiver_hash`       varchar(255)          DEFAULT NULL COMMENT '接收方摘要',
    `payload_json`        json                  DEFAULT NULL COMMENT '发送载荷',
    `provider_message_id` varchar(128)          DEFAULT NULL COMMENT '提供商消息ID',
    `response_json`       json                  DEFAULT NULL COMMENT '响应数据',
    `status`              varchar(32)  NOT NULL DEFAULT 'pending' COMMENT '状态',
    `request_ip`          varchar(64)           DEFAULT NULL COMMENT '请求IP',
    `sent_at`             datetime              DEFAULT NULL COMMENT '发送时间',
    `created_at`          datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`          datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_notify_log_channel_status` (`channel`, `status`),
    KEY `idx_notify_log_scene_created_at` (`scene`, `created_at`)
) COMMENT='系统-通知日志';

CREATE TABLE IF NOT EXISTS `sys_recovery_request`
(
    `id`                 varchar(32)  NOT NULL COMMENT '主键ID',
    `user_id`            varchar(32)           DEFAULT NULL COMMENT '用户ID',
    `account_hint`       varchar(255)          DEFAULT NULL COMMENT '账号线索',
    `contact_payload_json` json                DEFAULT NULL COMMENT '联系方式载荷',
    `reason`             text                  DEFAULT NULL COMMENT '申请原因',
    `attachments_json`   json                  DEFAULT NULL COMMENT '附件载荷',
    `status`             varchar(32)  NOT NULL DEFAULT 'pending' COMMENT '状态',
    `reviewer_id`        varchar(32)           DEFAULT NULL COMMENT '审核人ID',
    `review_note`        text                  DEFAULT NULL COMMENT '审核意见',
    `approved_ticket_id` varchar(32)           DEFAULT NULL COMMENT '审批通过后的票据ID',
    `created_at`         datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`         datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_recovery_request_status` (`status`),
    KEY `idx_recovery_request_user_id` (`user_id`)
) COMMENT='系统-账号恢复申请';

ALTER TABLE `sys_login_log`
    ADD COLUMN `login_method` varchar(32) NULL COMMENT '登录方式' AFTER `subject`,
    ADD COLUMN `primary_factor` varchar(32) NULL COMMENT '主认证因子' AFTER `login_method`,
    ADD COLUMN `provider_key` varchar(64) NULL COMMENT '社交提供商标识' AFTER `primary_factor`,
    ADD COLUMN `device` varchar(32) NULL COMMENT '登录设备' AFTER `provider_key`,
    ADD COLUMN `risk_level` varchar(16) NULL COMMENT '风险等级' AFTER `device`,
    ADD COLUMN `challenge_result` varchar(32) NULL COMMENT '挑战结果' AFTER `risk_level`;
