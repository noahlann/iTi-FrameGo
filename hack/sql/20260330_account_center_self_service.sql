ALTER TABLE `sys_user_attribute`
    ADD COLUMN `self_service_editable` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否允许用户自助编辑' AFTER `description`;

ALTER TABLE `sys_user_recovery_code`
    ADD COLUMN `code_mask` varchar(32) NOT NULL DEFAULT '' COMMENT '恢复码脱敏值' AFTER `code_hash`;
