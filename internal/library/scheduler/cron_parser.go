package scheduler

import (
	"time"

	cron "github.com/robfig/cron/v3"
)

var standardParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

func ParseCron(expr string) (cron.Schedule, error) {
	return standardParser.Parse(expr)
}

func NextFireTime(expr string, after time.Time) (time.Time, error) {
	schedule, err := ParseCron(expr)
	if err != nil {
		return time.Time{}, err
	}
	return schedule.Next(after), nil
}

func NextFireTimeInTZ(expr string, after time.Time, tz string) (time.Time, error) {
	if tz == "" {
		return NextFireTime(expr, after)
	}
	schedule, err := standardParser.Parse("CRON_TZ=" + tz + " " + expr)
	if err != nil {
		return time.Time{}, err
	}
	return schedule.Next(after), nil
}
