package errors

const (
	// 1000 以内（含）为 GoFrame 预留
	CodePointerConvertFailed = 9999
)

const (
	// Generic 通用错误段：1001~2000（预留）
	CodeGenericOperationFailed    = 1001
	CodeGenericCreateFailed       = 1002
	CodeGenericUpdateFailed       = 1003
	CodeGenericDeleteFailed       = 1004
	CodeGenericValidationFailed   = 1005
	CodeGenericParameterRequired  = 1006
	CodeGenericQueryFailed        = 1007
	CodeGenericConvertFailed      = 1008
	CodeGenericConfigurationError = 1009
	CodeGenericWriteFailed        = 1010
)

const (
	// User 异常段：10101~10200（预留）
	CodeUserNotFound          = 10101
	CodeUserExists            = 10102
	CodeUserDisabled          = 10103
	CodeUserDescryptErr       = 10104
	CodeUserPasswordErr       = 10105
	CodeUserUsernameExists    = 10107
	CodeUserPhoneBindExists   = 10108
	CodeUserPhoneDuplicated   = 10109
	CodeUserEmailBindExists   = 10110
	CodeUserEmailDuplicated   = 10111
	CodeUserSocialExists      = 10112
	CodeUserAttributeExists   = 10113
	CodeUserAttributeNotFound = 10114
	CodeUserIdRequired        = 10115
	CodeUserPasswordVerifyReq = 10116
)

const (
	// Nos 异常段：10201~10300（预留）
	CodeNosObjectIdentifierRequired = 10201
	CodeNosObjectInfoRequired       = 10202
	CodeNosObjectNotFound           = 10203
	CodeNosFileRequired             = 10204
	CodeNosThumbnailUnsupported     = 10205
	CodeNosThumbnailGenerateFail    = 10206
	CodeNosShareNotFound            = 10207
	CodeNosSharePasswordInvalid     = 10208
	CodeNosShareExpired             = 10209
	CodeNosShareAccessLimit         = 10210
	CodeNosVersionNotFound          = 10211
	CodeNosTaskDuplicate            = 10212
	CodeNosTaskNotFound             = 10213
	CodeNosDriverNotFound           = 10214
	CodeNosThumbnailStatusInvalid   = 10215
	CodeNosStorageUploadFailed      = 10216
	CodeNosStorageDownloadFailed    = 10217
	CodeNosStorageMergeFailed       = 10218
	CodeNosStorageOperationFailed   = 10219
	CodeNosParameterInvalid         = 10220
	CodeNosBlobNotFound             = 10221
	CodeNosAccessDenied             = 10222
	CodeNosHashMismatch             = 10223
)
const (
	// SysArea 异常段：10301~10400（预留）
	CodeSysAreaNotFound    = 10301
	CodeSysAreaQueryFailed = 10302
)

const (
	// SysAudit 异常段：10401~10500（预留）
	CodeSysAuditNotFound = 10401
)

const (
	// SysBlacklist 异常段：10501~10600（预留）
	CodeSysBlacklistNotFound = 10501
	CodeSysBlacklistBlocked  = 10502
)

const (
	// SysEms 异常段：10601~10700（预留）
	CodeSysEmsTemplatesEmpty         = 10601
	CodeSysEmsTemplateNotFound       = 10602
	CodeSysEmsSendTooFrequent        = 10603
	CodeSysEmsSendDailyLimit         = 10604
	CodeSysEmsEventVerifyUnnecessary = 10605
	CodeSysEmsCodeInvalid            = 10606
	CodeSysEmsCodeRetryLimit         = 10607
	CodeSysEmsCodeUsed               = 10608
	CodeSysEmsCodeExpired            = 10609
	CodeSysEmsCodeMismatch           = 10610
)

const (
	// SysEvent 异常段：10701~10800（预留）
	CodeSysEventPayloadInvalid = 10701
	CodeSysEventLogNotFound    = 10702
)

const (
	// SysSms 异常段：10801~10900（预留）
	CodeSysSmsContentOrCodeRequired       = 10801
	CodeSysSmsSendTooFrequent             = 10802
	CodeSysSmsSendDailyLimit              = 10803
	CodeSysSmsTemplateAliyunUnconfigured  = 10804
	CodeSysSmsTemplateTencentUnconfigured = 10805
	CodeSysSmsTemplateNotFound            = 10806
	CodeSysSmsDriverUnsupported           = 10807
	CodeSysSmsCodeSendFirst               = 10808
	CodeSysSmsCodeRetryLimit              = 10809
	CodeSysSmsCodeUsed                    = 10810
	CodeSysSmsCodeExpired                 = 10811
	CodeSysSmsCodeInvalid                 = 10812
)

const (
	// SysMenu 异常段：10901~11000（预留）
	CodeSysMenuCheckFailed              = 10902
	CodeSysMenuChildrenCheckFailed      = 10903
	CodeSysMenuChildrenExists           = 10919
	CodeSysMenuCreateFailed             = 10904
	CodeSysMenuDeleteFailed             = 10905
	CodeSysMenuDeleteSelectionRequired  = 10920
	CodeSysMenuDescendantCheckFailed    = 10906
	CodeSysMenuMoveDescendant           = 10918
	CodeSysMenuMoveSelf                 = 10917
	CodeSysMenuNotFound                 = 10914
	CodeSysMenuParentNotFound           = 10915
	CodeSysMenuParentCheckFailed        = 10907
	CodeSysMenuQueryFailed              = 10908
	CodeSysMenuRoleMenusQueryFailed     = 10909
	CodeSysMenuRoleRelationDeleteFailed = 10910
	CodeSysMenuStatusUpdateFailed       = 10911
	CodeSysMenuUpdateFailed             = 10912
	CodeSysMenuUserRolesQueryFailed     = 10913
)

const (
	// SysRole 异常段：11001~11100（预留）
	CodeSysRoleChildrenCheckFailed                = 11001
	CodeSysRoleChildrenExists                     = 11033
	CodeSysRoleCodeCheckFailed                    = 11002
	CodeSysRoleCodeEmpty                          = 11032
	CodeSysRoleCodeExists                         = 11025
	CodeSysRoleCircularInvalid                    = 11030
	CodeSysRoleConfigGetFailed                    = 11003
	CodeSysRoleCreateFailed                       = 11004
	CodeSysRoleDeleteStrategyInvalid              = 11027
	CodeSysRoleDeleteSelectionRequired            = 11034
	CodeSysRoleDeleteEventPublishFailed           = 11005
	CodeSysRoleDeleteFailed                       = 11006
	CodeSysRoleDescendantsQueryFailed             = 11007
	CodeSysRoleListQueryFailed                    = 11008
	CodeSysRoleMaxLevelReached                    = 11028
	CodeSysRoleMenuRelationCreateFailed           = 11009
	CodeSysRoleMenuRelationUpdateFailed           = 11010
	CodeSysRoleNotFound                           = 11026
	CodeSysRolePermissionAddFailed                = 11011
	CodeSysRolePermissionCurrentDeleteFailed      = 11012
	CodeSysRolePermissionDeleteFailed             = 11013
	CodeSysRolePermissionSyncFailed               = 11014
	CodeSysRolePermissionUpdateEventPublishFailed = 11015
	CodeSysRolePermissionsQueryFailed             = 11016
	CodeSysRolePromoteFailed                      = 11017
	CodeSysRoleQueryFailed                        = 11018
	CodeSysRoleRebuildFailed                      = 11019
	CodeSysRoleResourceRelationCreateFailed       = 11020
	CodeSysRoleResourceRelationUpdateFailed       = 11021
	CodeSysRoleSelfParentInvalid                  = 11029
	CodeSysRoleStatusUpdateFailed                 = 11022
	CodeSysRoleSubtreeDepthExceeded               = 11031
	CodeSysRoleUpdateFailed                       = 11023
	CodeSysRoleUserRelationDeleteFailed           = 11024
)

const (
	// SysDept 异常段：11101~11200（预留）
	CodeSysDeptCheckFailed           = 11101
	CodeSysDeptChildrenCheckFailed   = 11102
	CodeSysDeptChildrenExists        = 11117
	CodeSysDeptCreateFailed          = 11103
	CodeSysDeptDeleteFailed          = 11104
	CodeSysDeptDeleteSelectionReq    = 11119
	CodeSysDeptDescendantCheckFailed = 11105
	CodeSysDeptMoveDescendant        = 11116
	CodeSysDeptMoveSelf              = 11115
	CodeSysDeptNameCheckFailed       = 11106
	CodeSysDeptNameExists            = 11114
	CodeSysDeptNotFound              = 11112
	CodeSysDeptParentNotFound        = 11113
	CodeSysDeptParentCheckFailed     = 11107
	CodeSysDeptQueryFailed           = 11108
	CodeSysDeptStatusUpdateFailed    = 11109
	CodeSysDeptUpdateFailed          = 11110
	CodeSysDeptUsersCheckFailed      = 11111
	CodeSysDeptUsersExists           = 11118
)

const (
	// SysPost 异常段：11201~11300（预留）
	CodeSysPostCheckFailed        = 11201
	CodeSysPostCreateFailed       = 11202
	CodeSysPostDeleteFailed       = 11203
	CodeSysPostDeleteSelectionReq = 11212
	CodeSysPostNameCheckFailed    = 11204
	CodeSysPostNameExists         = 11210
	CodeSysPostNotFound           = 11209
	CodeSysPostQueryFailed        = 11205
	CodeSysPostStatusUpdateFailed = 11206
	CodeSysPostUpdateFailed       = 11207
	CodeSysPostUsersCheckFailed   = 11208
	CodeSysPostUsersExists        = 11211
)

const (
	// SysResource 异常段：11301~11400（预留）
	CodeSysResourceCheckFailed              = 11301
	CodeSysResourceCodeCheckFailed          = 11302
	CodeSysResourceCodeExists               = 11311
	CodeSysResourceCreateFailed             = 11303
	CodeSysResourceDeleteFailed             = 11304
	CodeSysResourceDeleteSelectionReq       = 11312
	CodeSysResourceNotFound                 = 11310
	CodeSysResourceQueryFailed              = 11305
	CodeSysResourceRoleRelationDeleteFailed = 11306
	CodeSysResourceRoleRelationSyncFailed   = 11307
	CodeSysResourceStatusUpdateFailed       = 11308
	CodeSysResourceUpdateFailed             = 11309
)

const (
	// SysConfig 异常段：11401~11500（预留）
	CodeSysConfigCreateFailed          = 11401
	CodeSysConfigDeleteFailed          = 11402
	CodeSysConfigDetailQueryFailed     = 11403
	CodeSysConfigGroupItemCreateFailed = 11404
	CodeSysConfigGroupItemUpdateFailed = 11405
	CodeSysConfigGroupQueryFailed      = 11406
	CodeSysConfigGroupRequired         = 11417
	CodeSysConfigGroupUpdateFailed     = 11407
	CodeSysConfigGroupsQueryFailed     = 11408
	CodeSysConfigDefaultProtected      = 11416
	CodeSysConfigKeyCheckFailed        = 11409
	CodeSysConfigKeyExists             = 11415
	CodeSysConfigListQueryFailed       = 11410
	CodeSysConfigNotFound              = 11414
	CodeSysConfigQueryFailed           = 11411
	CodeSysConfigResetFailed           = 11412
	CodeSysConfigUpdateFailed          = 11413
)

const (
	// SysDictType 异常段：11501~11600（预留）
	CodeSysDictTypeCheckFailed        = 11501
	CodeSysDictTypeCodeCheckFailed    = 11502
	CodeSysDictTypeCodeExists         = 11511
	CodeSysDictTypeCodeSyncFailed     = 11503
	CodeSysDictTypeCreateFailed       = 11504
	CodeSysDictTypeDataCheckFailed    = 11505
	CodeSysDictTypeDataExists         = 11512
	CodeSysDictTypeDeleteSelectionReq = 11513
	CodeSysDictTypeDeleteFailed       = 11506
	CodeSysDictTypeNotFound           = 11510
	CodeSysDictTypeQueryFailed        = 11507
	CodeSysDictTypeStatusUpdateFailed = 11508
	CodeSysDictTypeUpdateFailed       = 11509
)

const (
	// SysDictData 异常段：11601~11700（预留）
	CodeSysDictDataCheckFailed        = 11601
	CodeSysDictDataCreateFailed       = 11602
	CodeSysDictDataDeleteFailed       = 11603
	CodeSysDictDataDeleteSelectionReq = 11611
	CodeSysDictDataNotFound           = 11609
	CodeSysDictDataQueryFailed        = 11604
	CodeSysDictDataStatusUpdateFailed = 11605
	CodeSysDictDataTypeCheckFailed    = 11606
	CodeSysDictDataUpdateFailed       = 11607
	CodeSysDictDataValueCheckFailed   = 11608
	CodeSysDictDataValueExists        = 11610
)

const (
	// Auth 异常段：11701~11800（预留）
	CodeAuthConfigGetFailed         = 11701
	CodeAuthLoginFailed             = 11702
	CodeAuthSessionGetFailed        = 11703
	CodeAuthUserLoadFailed          = 11704
	CodeAuthActivationRequired      = 11705
	CodeAuthMFAVerifyRequired       = 11706
	CodeAuthMFACodeInvalid          = 11707
	CodeAuthMFATokenInvalid         = 11708
	CodeAuthProofInvalid            = 11709
	CodeAuthProofExpired            = 11710
	CodeAuthVerificationRequired    = 11711
	CodeAuthSocialProviderInvalid   = 11712
	CodeAuthSocialBindRequired      = 11713
	CodeAuthPasskeyNotReady         = 11714
	CodeAuthRecoveryRequestRequired = 11715
)

const (
	// SysScheduler 异常段：11801~11900（预留）
	CodeSysSchedulerNotFound             = 11801
	CodeSysSchedulerHandlerNotFound      = 11802
	CodeSysSchedulerTaskKeyExists        = 11803
	CodeSysSchedulerBuiltinProtected     = 11804
	CodeSysSchedulerInvalidScheduleType  = 11805
	CodeSysSchedulerInvalidCronExpr      = 11806
	CodeSysSchedulerInvalidInterval      = 11807
	CodeSysSchedulerOnceFireRequired     = 11808
	CodeSysSchedulerTaskRunning          = 11809
	CodeSysSchedulerConfigLoadFailed     = 11810
	CodeSysSchedulerListQueryFailed      = 11811
	CodeSysSchedulerDetailQueryFailed    = 11812
	CodeSysSchedulerCreateFailed         = 11813
	CodeSysSchedulerUpdateFailed         = 11814
	CodeSysSchedulerDeleteFailed         = 11815
	CodeSysSchedulerStatusUpdateFailed   = 11816
	CodeSysSchedulerTriggerFailed        = 11817
	CodeSysSchedulerLogListQueryFailed   = 11818
	CodeSysSchedulerLogDetailQueryFailed = 11819
	CodeSysSchedulerLogDeleteFailed      = 11820
	CodeSysSchedulerLogCleanFailed       = 11821
)
