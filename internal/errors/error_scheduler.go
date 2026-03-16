package errors

import "github.com/gogf/gf/v2/errors/gcode"

var (
	ErrSysSchedulerNotFound             = gcode.New(CodeSysSchedulerNotFound, "sys.scheduler.notfound", nil)
	ErrSysSchedulerHandlerNotFound      = gcode.New(CodeSysSchedulerHandlerNotFound, "sys.scheduler.handler.notfound", nil)
	ErrSysSchedulerTaskKeyExists        = gcode.New(CodeSysSchedulerTaskKeyExists, "sys.scheduler.taskkey.exists", nil)
	ErrSysSchedulerBuiltinProtected     = gcode.New(CodeSysSchedulerBuiltinProtected, "sys.scheduler.builtin.protected", nil)
	ErrSysSchedulerInvalidScheduleType  = gcode.New(CodeSysSchedulerInvalidScheduleType, "sys.scheduler.schedule_type.invalid", nil)
	ErrSysSchedulerInvalidCronExpr      = gcode.New(CodeSysSchedulerInvalidCronExpr, "sys.scheduler.cron.invalid", nil)
	ErrSysSchedulerInvalidInterval      = gcode.New(CodeSysSchedulerInvalidInterval, "sys.scheduler.interval.invalid", nil)
	ErrSysSchedulerOnceFireRequired     = gcode.New(CodeSysSchedulerOnceFireRequired, "sys.scheduler.once_fire_at.required", nil)
	ErrSysSchedulerTaskRunning          = gcode.New(CodeSysSchedulerTaskRunning, "sys.scheduler.task.running", nil)
	ErrSysSchedulerConfigLoadFailed     = gcode.New(CodeSysSchedulerConfigLoadFailed, "sys.scheduler.config.load.failed", nil)
	ErrSysSchedulerListQueryFailed      = gcode.New(CodeSysSchedulerListQueryFailed, "sys.scheduler.list.query.failed", nil)
	ErrSysSchedulerDetailQueryFailed    = gcode.New(CodeSysSchedulerDetailQueryFailed, "sys.scheduler.detail.query.failed", nil)
	ErrSysSchedulerCreateFailed         = gcode.New(CodeSysSchedulerCreateFailed, "sys.scheduler.create.failed", nil)
	ErrSysSchedulerUpdateFailed         = gcode.New(CodeSysSchedulerUpdateFailed, "sys.scheduler.update.failed", nil)
	ErrSysSchedulerDeleteFailed         = gcode.New(CodeSysSchedulerDeleteFailed, "sys.scheduler.delete.failed", nil)
	ErrSysSchedulerStatusUpdateFailed   = gcode.New(CodeSysSchedulerStatusUpdateFailed, "sys.scheduler.status.update.failed", nil)
	ErrSysSchedulerTriggerFailed        = gcode.New(CodeSysSchedulerTriggerFailed, "sys.scheduler.trigger.failed", nil)
	ErrSysSchedulerLogListQueryFailed   = gcode.New(CodeSysSchedulerLogListQueryFailed, "sys.scheduler.log.list.query.failed", nil)
	ErrSysSchedulerLogDetailQueryFailed = gcode.New(CodeSysSchedulerLogDetailQueryFailed, "sys.scheduler.log.detail.query.failed", nil)
	ErrSysSchedulerLogDeleteFailed      = gcode.New(CodeSysSchedulerLogDeleteFailed, "sys.scheduler.log.delete.failed", nil)
	ErrSysSchedulerLogCleanFailed       = gcode.New(CodeSysSchedulerLogCleanFailed, "sys.scheduler.log.clean.failed", nil)
)
