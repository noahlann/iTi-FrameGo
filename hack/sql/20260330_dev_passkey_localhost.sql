-- Development-only passkey bootstrap for local Vben admin.
-- Expected frontend origin: http://localhost:5777
-- Notes:
-- 1. Use localhost in browser, not 127.0.0.1, because rpId is configured as localhost.
-- 2. http://localhost is a secure context exception for WebAuthn in development.

UPDATE `sys_config`
SET `value` = 'true',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.enabled';

UPDATE `sys_config`
SET `value` = 'localhost',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.rpId';

UPDATE `sys_config`
SET `value` = 'iTi-FrameGo Dev',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.rpDisplayName';

UPDATE `sys_config`
SET `value` = '[\"http://localhost:5777\"]',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.rpOrigins';

UPDATE `sys_config`
SET `value` = 'false',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.requireResident';

UPDATE `sys_config`
SET `value` = 'preferred',
    `updated_at` = NOW()
WHERE `group_code` = 'social'
  AND `field_path` = 'passkey.requireUserVerification';
