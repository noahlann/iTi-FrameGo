INSERT INTO `sys_dict_type` (
    `id`, `name`, `code`, `desc`, `i18n_key`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), '用户性别', 'sys_user_gender', '用户性别字典', 'base.gender.title', 100, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_type` WHERE `code` = 'sys_user_gender'
);

INSERT INTO `sys_dict_type` (
    `id`, `name`, `code`, `desc`, `i18n_key`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), '高敏验证方式', 'auth_stepup_method', '账号安全高敏验证方式字典', 'authentication.accountCenterPreferredMethod', 110, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_type` WHERE `code` = 'auth_stepup_method'
);

INSERT INTO `sys_dict_type` (
    `id`, `name`, `code`, `desc`, `i18n_key`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), '登录方式', 'auth_login_method', '账号登录方式字典', 'authentication.accountCenterAuditMethod', 120, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_type` WHERE `code` = 'auth_login_method'
);

INSERT INTO `sys_dict_type` (
    `id`, `name`, `code`, `desc`, `i18n_key`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), '账号注销状态', 'auth_closure_status', '账号注销状态字典', 'authentication.accountCenterClosureStatusLabel', 130, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_type` WHERE `code` = 'auth_closure_status'
);

INSERT INTO `sys_dict_type` (
    `id`, `name`, `code`, `desc`, `i18n_key`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), '安全建议项', 'auth_security_suggestion', '个人中心安全建议项字典', 'authentication.accountCenterSecurityAssessmentTitle', 140, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_type` WHERE `code` = 'auth_security_suggestion'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'sys_user_gender', '保密', 'base.enum.gender.secure', 'secure', 'string', 'default', 1, '默认不公开性别', 10, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'sys_user_gender' AND `value` = 'secure'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'sys_user_gender', '男', 'base.enum.gender.male', 'male', 'string', 'primary', 0, '男性', 20, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'sys_user_gender' AND `value` = 'male'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'sys_user_gender', '女', 'base.enum.gender.female', 'female', 'string', 'success', 0, '女性', 30, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'sys_user_gender' AND `value` = 'female'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_stepup_method', '邮箱验证码', 'authentication.accountCenterMethodEmailCode', 'email_code', 'string', 'default', 0, '邮箱验证码高敏验证', 10, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_stepup_method' AND `value` = 'email_code'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_stepup_method', '短信验证码', 'authentication.accountCenterMethodSmsCode', 'sms_code', 'string', 'default', 0, '短信验证码高敏验证', 20, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_stepup_method' AND `value` = 'sms_code'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_stepup_method', '动态口令', 'authentication.totp', 'totp', 'string', 'success', 1, '动态口令验证', 30, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_stepup_method' AND `value` = 'totp'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_stepup_method', '恢复码', 'authentication.recoveryCode', 'recovery_code', 'string', 'warning', 0, '恢复码验证', 40, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_stepup_method' AND `value` = 'recovery_code'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_stepup_method', '通行密钥登录', 'authentication.passkeyLogin', 'passkey', 'string', 'primary', 0, '通行密钥高敏验证', 50, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_stepup_method' AND `value` = 'passkey'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_login_method', '密码登录', 'authentication.passwordLoginMethod', 'password', 'string', 'default', 1, '密码登录', 10, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_login_method' AND `value` = 'password'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_login_method', '验证码登录', 'authentication.codeLoginMethod', 'code', 'string', 'warning', 0, '验证码登录', 20, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_login_method' AND `value` = 'code'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_login_method', '社交登录', 'authentication.socialLoginMethod', 'social', 'string', 'primary', 0, '社交登录', 30, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_login_method' AND `value` = 'social'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_login_method', '平台手机号登录', 'authentication.platformPhoneLoginMethod', 'platform_phone', 'string', 'primary', 0, '平台手机号登录', 40, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_login_method' AND `value` = 'platform_phone'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_login_method', '通行密钥登录', 'authentication.passkeyLogin', 'passkey', 'string', 'success', 0, '通行密钥登录', 50, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_login_method' AND `value` = 'passkey'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_closure_status', '未申请', 'authentication.accountCenterClosureStatusNone', 'none', 'string', 'default', 1, '未申请注销', 10, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_closure_status' AND `value` = 'none'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_closure_status', '待注销', 'authentication.accountCenterClosureStatusPending', 'pending', 'string', 'warning', 0, '注销申请处理中', 20, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_closure_status' AND `value` = 'pending'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_closure_status', '已取消', 'authentication.accountCenterClosureStatusCancelled', 'cancelled', 'string', 'success', 0, '注销申请已取消', 30, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_closure_status' AND `value` = 'cancelled'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议绑定已验证手机号', 'authentication.accountCenterSuggestionBindPhone', 'bind_phone', 'string', 'warning', 0, '建议绑定手机号', 10, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'bind_phone'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议绑定已验证邮箱', 'authentication.accountCenterSuggestionBindEmail', 'bind_email', 'string', 'warning', 0, '建议绑定邮箱', 20, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'bind_email'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议开启登录两步验证', 'authentication.accountCenterSuggestionEnableTwoStep', 'enable_two_step', 'string', 'warning', 0, '建议开启两步验证', 30, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'enable_two_step'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议启用动态口令', 'authentication.accountCenterSuggestionEnableTotp', 'enable_totp', 'string', 'warning', 0, '建议启用动态口令', 40, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'enable_totp'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议绑定至少一个通行密钥', 'authentication.accountCenterSuggestionBindPasskey', 'bind_passkey', 'string', 'warning', 0, '建议绑定通行密钥', 50, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'bind_passkey'
);

INSERT INTO `sys_dict_data` (
    `id`, `type_code`, `label`, `i18n_key`, `value`, `value_type`, `list_class`, `is_default`, `desc`, `sort`, `status`,
    `created_at`, `created_by`, `updated_at`, `updated_by`
)
SELECT REPLACE(UUID(), '-', ''), 'auth_security_suggestion', '建议重新生成安全码', 'authentication.accountCenterSuggestionRegenerateRecoveryCodes', 'regen_recovery_codes', 'string', 'warning', 0, '建议重新生成恢复码', 60, 1,
       NOW(), 'system', NOW(), 'system'
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM `sys_dict_data` WHERE `type_code` = 'auth_security_suggestion' AND `value` = 'regen_recovery_codes'
);
