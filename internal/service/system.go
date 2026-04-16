// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"iTi-FrameGo/internal/library/iorm/handler"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/apidto"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	ISysArea interface {
		// List 获取地区列表
		List(ctx context.Context, in *systemdto.AreaQueryInp) (list []*entity.SysArea, err error)
		// Detail 获取地区详情
		Detail(ctx context.Context, id int64) (res *systemdto.AreaDetailModel, err error)
		// GetAreaTree 获取地区树
		GetAreaTree(ctx context.Context, pid *int64) ([]*systemdto.AreaTreeNode, error)
		// GetAreaByPid 根据父ID获取子地区
		GetAreaByPid(ctx context.Context, pid int64) (list []*entity.SysArea, err error)
		// GetAreaCascader 获取地区级联选择器数据
		GetAreaCascader(ctx context.Context) ([]*systemdto.AreaCascaderModel, error)
	}
	ISysAuditLog interface {
		// Record 记录审计日志（手动调用）
		Record(ctx context.Context, in *systemdto.AuditLogCreateInp) error
		// RealWrite 真实写入数据库
		RealWrite(ctx context.Context, log *entity.SysAuditLog) error
		// ListOrPage 查询审计日志列表
		ListOrPage(ctx context.Context, in *systemdto.AuditLogQueryInp) (res *systemdto.AuditLogListModel, totalCount int, err error)
		// Detail 查询审计日志详情
		Detail(ctx context.Context, id string) (*systemdto.AuditLogDetailModel, error)
		// Stats 统计审计日志
		Stats(ctx context.Context, in *systemdto.AuditLogStatsInp) ([]*systemdto.AuditLogStatsModel, error)
		// Delete 删除审计日志（仅超级管理员）
		Delete(ctx context.Context, ids []string) error
		// Clean 清理过期审计日志
		Clean(ctx context.Context) error
	}
	ISysBlackList interface {
		// Edit 修改/新增
		CreateOrEdit(ctx context.Context, in *entity.SysBlacklist) (err error)
		// Delete 删除
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// Status 更新状态
		Status(ctx context.Context, in *systemdto.BlacklistStatusInp) (err error)
		// 获取指定信息
		Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysBlacklist, err error)
		// List 获取列表
		ListOrPage(ctx context.Context, in *systemdto.BlacklistListInp) (list []*entity.SysBlacklist, totalCount int, err error)
		// Load 加载黑名单
		Load(ctx context.Context)
		// VerifyRequest 验证请求的访问IP是否在黑名单，如果存在则返回错误
		VerifyRequest(r *ghttp.Request) (err error)
	}
	ISysConfig interface {
		ListOrPage(ctx context.Context, in *systemdto.ConfigListInp) (*systemdto.ConfigListModel, int, error)
		Detail(ctx context.Context, in *systemdto.ConfigDetailInp) (*systemdto.ConfigItem, error)
		Create(ctx context.Context, in *systemdto.ConfigCreateInp) error
		Update(ctx context.Context, in *systemdto.ConfigUpdateInp) error
		Delete(ctx context.Context, in *systemdto.ConfigDeleteInp) error
		Reset(ctx context.Context, in *systemdto.ConfigResetInp) error
		GroupList(ctx context.Context) (*systemdto.ConfigGroupListModel, error)
		GetConfigByGroup(ctx context.Context, in *systemdto.GetConfigInp) (*systemdto.GetConfigModel, error)
		UpdateByGroup(ctx context.Context, in *systemdto.UpdateConfigInp) error
		SyncConfig(ctx context.Context, groups ...string) error
	}
	ISysDept interface {
		// ListOrPage 获取部门列表或分页
		ListOrPage(ctx context.Context, in *systemdto.DeptQueryInp) (list []*entity.SysDept, totalCount int, err error)
		// Detail 获取部门详情
		Detail(ctx context.Context, id string) (res *systemdto.DeptDetailModel, err error)
		// Create 创建部门
		Create(ctx context.Context, in *systemdto.DeptCreateInp) error
		// Update 更新部门
		Update(ctx context.Context, in *systemdto.DeptUpdateInp) error
		// Delete 删除部门
		Delete(ctx context.Context, ids []string) error
		// GetDeptTree 获取部门树
		GetDeptTree(ctx context.Context, pid string) ([]*systemdto.DeptTreeNode, error)
		// Status 更新部门状态
		Status(ctx context.Context, in *systemdto.DeptStatusInp) error
	}
	ISysDict interface {
		// TypeListOrPage 获取字典类型列表或分页
		TypeListOrPage(ctx context.Context, in *systemdto.DictTypeQueryInp) (list []*entity.SysDictType, totalCount int, err error)
		// TypeDetail 获取字典类型详情
		TypeDetail(ctx context.Context, id string) (res *systemdto.DictTypeDetailModel, err error)
		// TypeCreate 创建字典类型
		TypeCreate(ctx context.Context, in *systemdto.DictTypeCreateInp) error
		// TypeUpdate 更新字典类型
		TypeUpdate(ctx context.Context, in *systemdto.DictTypeUpdateInp) error
		// TypeDelete 删除字典类型
		TypeDelete(ctx context.Context, ids []string) error
		// TypeStatus 更新字典类型状态
		TypeStatus(ctx context.Context, in *systemdto.DictTypeStatusInp) error
		// DataListOrPage 获取字典数据列表或分页
		DataListOrPage(ctx context.Context, in *systemdto.DictDataQueryInp) (list []*entity.SysDictData, totalCount int, err error)
		// DataDetail 获取字典数据详情
		DataDetail(ctx context.Context, id string) (res *systemdto.DictDataDetailModel, err error)
		// DataCreate 创建字典数据
		DataCreate(ctx context.Context, in *systemdto.DictDataCreateInp) error
		// DataUpdate 更新字典数据
		DataUpdate(ctx context.Context, in *systemdto.DictDataUpdateInp) error
		// DataDelete 删除字典数据
		DataDelete(ctx context.Context, ids []string) error
		// DataStatus 更新字典数据状态
		DataStatus(ctx context.Context, in *systemdto.DictDataStatusInp) error
		// GetDataByTypeCode 根据类型编码获取字典数据（带缓存）
		GetDataByTypeCode(ctx context.Context, typeCode string) ([]*systemdto.DictDataModel, error)
	}
	ISysEms interface {
		// Send 发送邮件
		Send(ctx context.Context, in *commondto.SendEmsInp) (err error)
		// GetTemplate 获取指定邮件模板
		GetTemplate(ctx context.Context, template string, smtpConfig *model.EmailConfig) (val string, err error)
		// AllowSend 是否允许发送
		AllowSend(ctx context.Context, models *entity.SysEmsLog, cfg *model.EmailConfig) (err error)
		// NowDayIpSendCount 当天IP累计发送次数
		NowDayIpSendCount(ctx context.Context, event string) (count int, err error)
		// VerifyCode 校验验证码
		VerifyCode(ctx context.Context, in *commondto.VerifyEmsCodeInp) (err error)
	}
	ISysEmsLog interface {
		// 修改/新增
		CreateOrEdit(ctx context.Context, in *entity.SysEmsLog) (err error)
		// Delete 删除
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// Status 更新状态
		Status(ctx context.Context, in *systemdto.EmsStatusInp) (err error)
		// 获取指定字典类型信息
		Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysEmsLog, err error)
		// 获取列表或分页
		ListOrPage(ctx context.Context, in *systemdto.EmsLogQueryInp) (list []*entity.SysEmsLog, totalCount int, err error)
	}
	ISysEventLog interface {
		// ListOrPage 查询事件日志列表
		ListOrPage(ctx context.Context, in *systemdto.EventLogQueryInp) (list []*entity.SysEventLog, totalCount int, err error)
		// Detail 查询事件日志详情
		Detail(ctx context.Context, id string) (*systemdto.EventLogDetailModel, error)
		// HandleListOrPage 查询事件处理日志列表
		HandleListOrPage(ctx context.Context, in *systemdto.EventHandleLogQueryInp) (list []*entity.SysEventHandleLog, totalCount int, err error)
		// Stats 统计事件日志
		Stats(ctx context.Context, in *systemdto.EventLogStatsInp) ([]*systemdto.EventLogStatsModel, error)
		// Retry 重试失败的事件
		Retry(ctx context.Context, eventId string, handlerName string) (bool, string, error)
		// BatchRetry 批量重试失败的事件
		BatchRetry(ctx context.Context, eventIds []string) (successCount int, failCount int, messages []string, err error)
		// GetMetrics 获取事件总线监控指标
		GetMetrics(ctx context.Context) (*systemdto.EventBusMetrics, error)
		// GetRegisteredEvents 获取所有已注册的事件
		GetRegisteredEvents(ctx context.Context) ([]*systemdto.RegisteredEventModel, error)
		// Delete 删除事件日志
		Delete(ctx context.Context, ids []string) error
		// Clean 清理过期事件日志
		Clean(ctx context.Context, retentionDays int) error
		// WriteEventLog 写入事件日志（由事件日志记录器调用）
		WriteEventLog(ctx context.Context, log *entity.SysEventLog) error
		// WriteEventHandleLog 写入事件处理日志（由事件日志记录器调用）
		WriteEventHandleLog(ctx context.Context, log *entity.SysEventHandleLog) error
		// BatchWriteEventHandleLogs 批量写入事件处理日志
		BatchWriteEventHandleLogs(ctx context.Context, logs []*entity.SysEventHandleLog) error
	}
	ISysLog interface {
		// Model 请求日志Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// RealWrite 真实写入
		RealWrite(ctx context.Context, log *entity.SysLog) (err error)
		Detail(ctx context.Context, in *basedto.IdInp) (res *systemdto.SysLogModel, err error)
		// 删除请求日志
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// Clean 清理过期请求日志
		Clean(ctx context.Context, retentionDays int) (err error)
		// 请求日志列表
		ListOrPage(ctx context.Context, in *systemdto.SysLogQueryInp) (list []*systemdto.SysLogModel, totalCount int, err error)
		// AutoLog 根据配置自动记录请求日志
		AutoLog(ctx context.Context) error
		// AnalysisLog 解析日志数据
		AnalysisLog(ctx context.Context) *entity.SysLog
		// SimplifyHeaderParams 过滤掉请求头中的大参数
		SimplifyHeaderParams(data *gjson.Json) *gjson.Json
	}
	ISysLoginLog interface {
		// 登录日志Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Export 导出登录日志
		Export(ctx context.Context, in *systemdto.LoginLogQueryInp) (err error)
		// 获取登录日志列表
		ListOrPage(ctx context.Context, in *systemdto.LoginLogQueryInp) (list []*systemdto.LoginLogModel, totalCount int, err error)
		// 删除登录日志
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// Clean 清理过期登录日志
		Clean(ctx context.Context, retentionDays int) (err error)
		// Push 推送登录日志
		Push(ctx context.Context, in *systemdto.LoginLogPushInp)
		// RealWrite 真实写入
		RealWrite(ctx context.Context, models *entity.SysLoginLog) (err error)
	}
	ISysMenu interface {
		// ListOrPage 获取菜单列表或分页
		ListOrPage(ctx context.Context, in *systemdto.MenuQueryInp) (list []*entity.SysMenu, totalCount int, err error)
		// Detail 获取菜单详情
		Detail(ctx context.Context, id string) (res *systemdto.MenuDetailModel, err error)
		// Create 创建菜单
		Create(ctx context.Context, in *systemdto.MenuCreateInp) error
		// Update 更新菜单
		Update(ctx context.Context, in *systemdto.MenuUpdateInp) error
		// Delete 删除菜单
		Delete(ctx context.Context, ids []string) error
		// GetMenuTree 获取菜单树
		GetMenuTree(ctx context.Context, pid string) ([]*systemdto.MenuTreeNode, error)
		// GetUserMenuTree 获取用户菜单树
		GetUserMenuTree(ctx context.Context, userId string) ([]*systemdto.MenuTreeNode, error)
		// CheckDuplicated 检查菜单名称或路径是否重复
		CheckDuplicated(ctx context.Context, in *systemdto.MenuCheckDuplicatedInp) (bool, error)
		// Status 更新菜单状态
		Status(ctx context.Context, in *systemdto.MenuStatusInp) error
	}
	ISysPost interface {
		// ListOrPage 获取岗位列表或分页
		ListOrPage(ctx context.Context, in *systemdto.PostQueryInp) (list []*entity.SysPost, totalCount int, err error)
		// Detail 获取岗位详情
		Detail(ctx context.Context, id string) (res *systemdto.PostDetailModel, err error)
		// Create 创建岗位
		Create(ctx context.Context, in *systemdto.PostCreateInp) error
		// Update 更新岗位
		Update(ctx context.Context, in *systemdto.PostUpdateInp) error
		// Delete 删除岗位
		Delete(ctx context.Context, ids []string) error
		// Status 更新岗位状态
		Status(ctx context.Context, in *systemdto.PostStatusInp) error
	}
	ISysResource interface {
		// ListOrPage 获取资源列表或分页
		ListOrPage(ctx context.Context, in *systemdto.ResourceQueryInp) (list []*entity.SysResources, totalCount int, err error)
		// Detail 获取资源详情
		Detail(ctx context.Context, id string) (res *systemdto.ResourceDetailModel, err error)
		// Create 创建资源
		Create(ctx context.Context, in *systemdto.ResourceCreateInp) error
		// Update 更新资源
		Update(ctx context.Context, in *systemdto.ResourceUpdateInp) error
		// Delete 删除资源
		Delete(ctx context.Context, ids []string) error
		// Status 更新资源状态
		Status(ctx context.Context, in *systemdto.ResourceStatusInp) error
		// GetResourceGroup 获取资源分组列表
		GetResourceGroup(ctx context.Context) ([]*systemdto.ResourceGroupModel, error)
		// CheckCode 检查权限码是否重复
		CheckCode(ctx context.Context, in *systemdto.ResourceCheckCodeInp) error
	}
	ISysRole interface {
		// ListOrPage 获取角色列表或分页
		ListOrPage(ctx context.Context, in *systemdto.RoleQueryInp) (list []*entity.SysRole, totalCount int, err error)
		// Detail 获取角色详情
		Detail(ctx context.Context, id string) (res *systemdto.RoleDetailModel, err error)
		// AuthorizationDetail 获取角色授权详情
		AuthorizationDetail(ctx context.Context, id string) (res *systemdto.RoleAuthorizationDetailModel, err error)
		// Create 创建角色
		Create(ctx context.Context, in *systemdto.RoleCreateInp) error
		// Update 更新角色
		Update(ctx context.Context, in *systemdto.RoleUpdateInp) error
		UpdateMenus(ctx context.Context, in *systemdto.RoleMenusUpdateInp) error
		UpdateDataScope(ctx context.Context, in *systemdto.RoleDataScopeUpdateInp) error
		UpdateResourceGrants(ctx context.Context, in *systemdto.RoleResourceGrantsUpdateInp) error
		// Delete 删除角色
		Delete(ctx context.Context, ids []string) error
		// Status 更新角色状态
		Status(ctx context.Context, in *systemdto.RoleStatusInp) error
		// CheckCode 检查角色编码是否重复
		CheckCode(ctx context.Context, in *systemdto.RoleCheckCodeInp) error
		// GetRoleById 根据ID获取角色
		GetRoleById(ctx context.Context, roleId string) (*entity.SysRole, error)
		// CreateRole 创建角色
		CreateRole(ctx context.Context, role *do.SysRole) error
		// UpdateRole 更新角色
		UpdateRole(ctx context.Context, roleId string, role *do.SysRole) error
		// DeleteRole 删除角色
		DeleteRole(ctx context.Context, roleId string) error
		// GetAllRolesByIds 获取角色及其所有祖先角色
		GetAllRolesByIds(ctx context.Context, roleIds []string) ([]*entity.SysRole, error)
		// GetRoleTree 获取角色树
		GetRoleTree(ctx context.Context) ([]*tree.Node, error)
		// GetRoleTreeByParentId 获取指定父角色下的角色树
		GetRoleTreeByParentId(ctx context.Context, parentId string) ([]*tree.Node, error)
		// GetRoleAncestors 获取角色的所有祖先（面包屑导航）
		GetRoleAncestors(ctx context.Context, roleId string) ([]*entity.SysRole, error)
	}
	ISysScheduler interface {
		ListOrPage(ctx context.Context, in *systemdto.SchedulerTaskQueryInp) (*systemdto.SchedulerTaskListModel, int, error)
		Detail(ctx context.Context, in *systemdto.SchedulerTaskDetailInp) (*systemdto.SchedulerTaskDetailModel, error)
		Create(ctx context.Context, in *systemdto.SchedulerTaskCreateInp) error
		Update(ctx context.Context, in *systemdto.SchedulerTaskUpdateInp) error
		Delete(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error
		Enable(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error
		Disable(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error
		Trigger(ctx context.Context, in *systemdto.SchedulerTaskTriggerInp) (*systemdto.SchedulerTriggerModel, error)
		LogPage(ctx context.Context, in *systemdto.SchedulerLogQueryInp) (*systemdto.SchedulerLogListModel, int, error)
		LogDetail(ctx context.Context, in *systemdto.SchedulerLogDetailInp) (*entity.SysSchedulerLog, error)
		LogDelete(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error
		LogClean(ctx context.Context, retentionDays int) error
		RegisteredHandlers(ctx context.Context) []*libscheduler.HandlerMeta
	}
	ISysSms interface {
		SendSms(ctx context.Context, in *commondto.SendSmsInp) (data *entity.SysSmsLog, err error)
		SendCode(ctx context.Context, in *commondto.SendSmsInp) (data *entity.SysSmsLog, err error)
		// AllowSend 是否允许发送
		AllowSend(ctx context.Context, models *entity.SysSmsLog, cfg *model.SmsConfig) (err error)
		// NowDayIpSendCount 当天IP累计发送次数
		NowDayIpSendCount(ctx context.Context, event string) (count int, err error)
		// 获取配置中的短信模板
		GetTemplate(ctx context.Context, template string, cfg *model.SmsConfig) (val string, err error)
		// VerifyCode 校验验证码
		VerifyCode(ctx context.Context, in *commondto.VerifySmsCodeInp) (err error)
	}
	ISysSmsLog interface {
		// 修改/新增
		CreateOrEdit(ctx context.Context, in *entity.SysSmsLog) (err error)
		// 删除
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// 获取指定字典类型信息
		Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysSmsLog, err error)
		// 获取列表
		ListOrPage(ctx context.Context, in *systemdto.SmsLogQueryInp) (list []*entity.SysSmsLog, totalCount int, err error)
	}
	ISysUser interface {
		CheckDuplicated(ctx context.Context, user *systemdto.UserCheckDuplicatedInp) (err error)
		Create(ctx context.Context, in *systemdto.UserCreateInp) (err error)
		Update(ctx context.Context, in *systemdto.UserUpdateInp) (err error)
		ListOrPage(ctx context.Context, in *systemdto.SysUserQueryInp) (res *systemdto.UserListModel, totalCount int, err error)
		Delete(ctx context.Context, in *basedto.IdsInp) (err error)
		// 重置或修改密码
		ResetOrModifyPassword(ctx context.Context, in *apidto.ResetOrModifyPasswordInp) (newPassword string, err error)
		// 获取完整用户信息
		GetFullUser(ctx context.Context, userOrId any, options ...model.FullUserOption) (ret *model.FullUserModel, err error)
		// 更新用户角色关联
		UpdateUserRoles(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error)
		// 更新用户部门关联
		UpdateUserDepts(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error)
		// 更新用户岗位关联
		UpdateUserPosts(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error)
		TotpSetup(ctx context.Context, in *apidto.SecurityTotpSetupInp) (res *apidto.SecurityTotpSetupModel, err error)
		TotpConfirm(ctx context.Context, in *apidto.SecurityTotpConfirmInp) (codes []string, err error)
		TotpDisable(ctx context.Context, in *apidto.SecurityTotpDisableInp) (err error)
		RegenerateRecoveryCodes(ctx context.Context, in *apidto.SecurityRecoveryCodesRegenerateInp) (codes []string, err error)
		PasskeyRegisterOptions(ctx context.Context, in *apidto.SecurityPasskeyRegisterOptionsInp) (res *apidto.SecurityPasskeyOptionsModel, err error)
		PasskeyRegisterVerify(ctx context.Context, in *apidto.SecurityPasskeyRegisterVerifyInp) (err error)
		PasskeyDelete(ctx context.Context, in *apidto.SecurityPasskeyDeleteInp) (err error)
		SettingsOverview(ctx context.Context) (*apidto.UserSettingsOverviewModel, error)
		SocialProviderList(ctx context.Context) ([]*apidto.UserSettingsSocialProviderModel, error)
		UpdateSettingsProfile(ctx context.Context, in *apidto.UserSettingsProfileUpdateInp) error
		ChangeOwnUsername(ctx context.Context, in *apidto.UserSettingsUsernameChangeInp) error
		SendPhoneCode(ctx context.Context, in *apidto.UserSettingsPhoneCodeSendInp) error
		UpdateOwnPhone(ctx context.Context, in *apidto.UserSettingsPhoneUpdateInp) error
		SendEmailCode(ctx context.Context, in *apidto.UserSettingsEmailCodeSendInp) error
		UpdateOwnEmail(ctx context.Context, in *apidto.UserSettingsEmailUpdateInp) error
		StartPhoneChange(ctx context.Context, in *apidto.UserSettingsPhoneStartInp) error
		ConfirmPhoneChange(ctx context.Context, in *apidto.UserSettingsPhoneConfirmInp) error
		StartPhoneUnbind(ctx context.Context, in *apidto.UserSettingsPhoneUnbindStartInp) error
		DeleteOwnPhone(ctx context.Context, in *apidto.UserSettingsPhoneDeleteInp) error
		StartEmailChange(ctx context.Context, in *apidto.UserSettingsEmailStartInp) error
		ConfirmEmailChange(ctx context.Context, in *apidto.UserSettingsEmailConfirmInp) error
		StartEmailUnbind(ctx context.Context, in *apidto.UserSettingsEmailUnbindStartInp) error
		DeleteOwnEmail(ctx context.Context, in *apidto.UserSettingsEmailDeleteInp) error
		SocialBindStart(ctx context.Context, in *apidto.UserSettingsSocialBindStartInp) (*apidto.UserSettingsSocialBindStartModel, error)
		SocialBindComplete(ctx context.Context, in *apidto.UserSettingsSocialBindCompleteInp) error
		SecurityUnbindSocialV2(ctx context.Context, in *apidto.UserSettingsSocialUnbindInp) error
		UpdateLoginPreferences(ctx context.Context, in *apidto.UserSettingsLoginPreferencesUpdateInp) ([]string, error)
		ChangeOwnPassword(ctx context.Context, in *apidto.UserSettingsPasswordChangeInp) error
		PasskeyUpdate(ctx context.Context, in *apidto.UserSettingsPasskeyUpdateInp) error
		RequestAccountClosure(ctx context.Context, in *apidto.UserSettingsAccountClosureRequestInp) (*apidto.UserSettingsClosureModel, error)
		SettingsAttributes(ctx context.Context) ([]*apidto.UserSettingsAttributeGroupModel, error)
		UpdateSettingsAttribute(ctx context.Context, in *apidto.UserSettingsAttributeUpdateInp) error
		SettingsAuditLoginPage(ctx context.Context, in *apidto.UserSettingsLoginAuditPageInp) (list []*apidto.UserSettingsLoginAuditRecordModel, total int, err error)
		StartOperationVerification(ctx context.Context, in *apidto.VerificationOperationStartInp) (*apidto.VerificationOperationStartModel, error)
		VerifyOperation(ctx context.Context, in *apidto.VerificationOperationVerifyInp) (*apidto.VerificationOperationVerifyModel, error)
	}
	ISysUserAttribute interface {
		// ListOrPage 获取用户属性列表或分页（按分组查询）
		ListOrPage(ctx context.Context, in *systemdto.UserAttributeQueryInp) (list []*entity.SysUserAttribute, totalCount int, err error)
		// Create 创建用户属性
		Create(ctx context.Context, in *systemdto.UserAttributeCreateInp) error
		// Update 更新用户属性
		Update(ctx context.Context, in *systemdto.UserAttributeUpdateInp) error
		// Delete 删除用户属性
		Delete(ctx context.Context, in *basedto.IdsInp) error
		// GetUserAttributes 获取用户的所有属性（返回Map结构，支持类型转换）
		GetUserAttributes(ctx context.Context, userId string) (*gmap.Map, error)
		// GetUserAttributesByGroup 获取用户指定分组的属性（返回 gmap，支持类型转换）
		GetUserAttributesByGroup(ctx context.Context, userId string, attrGroup string) (*gmap.Map, error)
		// GetUserAttributeGroups 获取用户的所有属性分组
		GetUserAttributeGroups(ctx context.Context, userId string) ([]string, error)
		// BatchSet 批量设置用户属性（支持单个或多个分组）
		BatchSet(ctx context.Context, in *systemdto.UserAttributeBatchSetInp) error
		// DeleteByUser 删除用户的所有属性
		DeleteByUser(ctx context.Context, userId string) error
		// DeleteByUserAndGroup 删除用户指定分组的所有属性
		DeleteByUserAndGroup(ctx context.Context, userId string, attrGroup string) error
	}
)

var (
	localSysArea          ISysArea
	localSysAuditLog      ISysAuditLog
	localSysBlackList     ISysBlackList
	localSysConfig        ISysConfig
	localSysDept          ISysDept
	localSysDict          ISysDict
	localSysEms           ISysEms
	localSysEmsLog        ISysEmsLog
	localSysEventLog      ISysEventLog
	localSysLog           ISysLog
	localSysLoginLog      ISysLoginLog
	localSysMenu          ISysMenu
	localSysPost          ISysPost
	localSysResource      ISysResource
	localSysRole          ISysRole
	localSysScheduler     ISysScheduler
	localSysSms           ISysSms
	localSysSmsLog        ISysSmsLog
	localSysUser          ISysUser
	localSysUserAttribute ISysUserAttribute
)

func SysArea() ISysArea {
	if localSysArea == nil {
		panic("implement not found for interface ISysArea, forgot register?")
	}
	return localSysArea
}

func RegisterSysArea(i ISysArea) {
	localSysArea = i
}

func SysAuditLog() ISysAuditLog {
	if localSysAuditLog == nil {
		panic("implement not found for interface ISysAuditLog, forgot register?")
	}
	return localSysAuditLog
}

func RegisterSysAuditLog(i ISysAuditLog) {
	localSysAuditLog = i
}

func SysBlackList() ISysBlackList {
	if localSysBlackList == nil {
		panic("implement not found for interface ISysBlackList, forgot register?")
	}
	return localSysBlackList
}

func RegisterSysBlackList(i ISysBlackList) {
	localSysBlackList = i
}

func SysConfig() ISysConfig {
	if localSysConfig == nil {
		panic("implement not found for interface ISysConfig, forgot register?")
	}
	return localSysConfig
}

func RegisterSysConfig(i ISysConfig) {
	localSysConfig = i
}

func SysDept() ISysDept {
	if localSysDept == nil {
		panic("implement not found for interface ISysDept, forgot register?")
	}
	return localSysDept
}

func RegisterSysDept(i ISysDept) {
	localSysDept = i
}

func SysDict() ISysDict {
	if localSysDict == nil {
		panic("implement not found for interface ISysDict, forgot register?")
	}
	return localSysDict
}

func RegisterSysDict(i ISysDict) {
	localSysDict = i
}

func SysEms() ISysEms {
	if localSysEms == nil {
		panic("implement not found for interface ISysEms, forgot register?")
	}
	return localSysEms
}

func RegisterSysEms(i ISysEms) {
	localSysEms = i
}

func SysEmsLog() ISysEmsLog {
	if localSysEmsLog == nil {
		panic("implement not found for interface ISysEmsLog, forgot register?")
	}
	return localSysEmsLog
}

func RegisterSysEmsLog(i ISysEmsLog) {
	localSysEmsLog = i
}

func SysEventLog() ISysEventLog {
	if localSysEventLog == nil {
		panic("implement not found for interface ISysEventLog, forgot register?")
	}
	return localSysEventLog
}

func RegisterSysEventLog(i ISysEventLog) {
	localSysEventLog = i
}

func SysLog() ISysLog {
	if localSysLog == nil {
		panic("implement not found for interface ISysLog, forgot register?")
	}
	return localSysLog
}

func RegisterSysLog(i ISysLog) {
	localSysLog = i
}

func SysLoginLog() ISysLoginLog {
	if localSysLoginLog == nil {
		panic("implement not found for interface ISysLoginLog, forgot register?")
	}
	return localSysLoginLog
}

func RegisterSysLoginLog(i ISysLoginLog) {
	localSysLoginLog = i
}

func SysMenu() ISysMenu {
	if localSysMenu == nil {
		panic("implement not found for interface ISysMenu, forgot register?")
	}
	return localSysMenu
}

func RegisterSysMenu(i ISysMenu) {
	localSysMenu = i
}

func SysPost() ISysPost {
	if localSysPost == nil {
		panic("implement not found for interface ISysPost, forgot register?")
	}
	return localSysPost
}

func RegisterSysPost(i ISysPost) {
	localSysPost = i
}

func SysResource() ISysResource {
	if localSysResource == nil {
		panic("implement not found for interface ISysResource, forgot register?")
	}
	return localSysResource
}

func RegisterSysResource(i ISysResource) {
	localSysResource = i
}

func SysRole() ISysRole {
	if localSysRole == nil {
		panic("implement not found for interface ISysRole, forgot register?")
	}
	return localSysRole
}

func RegisterSysRole(i ISysRole) {
	localSysRole = i
}

func SysScheduler() ISysScheduler {
	if localSysScheduler == nil {
		panic("implement not found for interface ISysScheduler, forgot register?")
	}
	return localSysScheduler
}

func RegisterSysScheduler(i ISysScheduler) {
	localSysScheduler = i
}

func SysSms() ISysSms {
	if localSysSms == nil {
		panic("implement not found for interface ISysSms, forgot register?")
	}
	return localSysSms
}

func RegisterSysSms(i ISysSms) {
	localSysSms = i
}

func SysSmsLog() ISysSmsLog {
	if localSysSmsLog == nil {
		panic("implement not found for interface ISysSmsLog, forgot register?")
	}
	return localSysSmsLog
}

func RegisterSysSmsLog(i ISysSmsLog) {
	localSysSmsLog = i
}

func SysUser() ISysUser {
	if localSysUser == nil {
		panic("implement not found for interface ISysUser, forgot register?")
	}
	return localSysUser
}

func RegisterSysUser(i ISysUser) {
	localSysUser = i
}

func SysUserAttribute() ISysUserAttribute {
	if localSysUserAttribute == nil {
		panic("implement not found for interface ISysUserAttribute, forgot register?")
	}
	return localSysUserAttribute
}

func RegisterSysUserAttribute(i ISysUserAttribute) {
	localSysUserAttribute = i
}
