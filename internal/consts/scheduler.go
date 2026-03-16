package consts

const (
	ScheduleTypeCron     = "cron"
	ScheduleTypeInterval = "interval"
	ScheduleTypeOnce     = "once"
)

const (
	ConcurrencyPolicyForbid = "forbid"
	ConcurrencyPolicyAllow  = "allow"
)

const (
	SchedulerTaskDisabled = 0
	SchedulerTaskEnabled  = 1
)

const (
	SchedulerRunningNo  = 0
	SchedulerRunningYes = 1
)

const (
	SchedulerLogStatusRunning = 0
	SchedulerLogStatusSuccess = 1
	SchedulerLogStatusFailed  = 2
	SchedulerLogStatusTimeout = 3
	SchedulerLogStatusSkipped = 4
)

const (
	SchedulerTriggerAuto   = "auto"
	SchedulerTriggerManual = "manual"
)

const (
	SchedulerAuditModule = "任务调度"
)
