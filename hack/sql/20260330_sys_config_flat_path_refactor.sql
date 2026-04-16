ALTER TABLE `sys_config`
    CHANGE COLUMN `group` `group_code` varchar(64) NOT NULL COMMENT '配置分组',
    CHANGE COLUMN `key` `field_path` varchar(191) NOT NULL COMMENT '字段路径',
    MODIFY COLUMN `name` varchar(128) NOT NULL DEFAULT '' COMMENT '字段名称',
    MODIFY COLUMN `type` varchar(32) NOT NULL COMMENT '值类型',
    MODIFY COLUMN `value` longtext NULL COMMENT '当前值，NULL表示回退默认值',
    MODIFY COLUMN `default_value` longtext NOT NULL COMMENT '默认值',
    MODIFY COLUMN `desc` varchar(255) NOT NULL DEFAULT '' COMMENT '描述',
    ADD COLUMN `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注' AFTER `desc`,
    ADD COLUMN `is_secret` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否敏感字段' AFTER `status`,
    DROP COLUMN `is_default`;

ALTER TABLE `sys_config`
    ADD UNIQUE KEY `uk_sys_config_group_path` (`group_code`, `field_path`),
    ADD KEY `idx_sys_config_group_status_sort` (`group_code`, `status`, `sort`);

-- 说明：
-- 1. 本脚本仅完成 sys_config 的结构迁移，不直接改写旧 key 到新 field_path。
-- 2. 旧数据迁移由应用层 SyncConfig 自动完成：代码 schema 会根据 legacy tag 将旧 field_path 重命名为新路径。
-- 3. 执行本脚本后，请启动应用或调用 /config/sync 接口完成字段补齐与旧路径迁移。
