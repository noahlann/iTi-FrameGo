-- Final permission cleanup: Authorizer is now the only runtime authorization core.
-- Casbin policy storage is intentionally removed and should not be regenerated.

DROP TABLE IF EXISTS `sys_role_casbin`;
