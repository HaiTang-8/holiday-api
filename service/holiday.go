package service

import (
	"fmt"
	"holiday-api/data"
	"time"
)

const (
	ScheduleDouble   = "double"
	ScheduleSingle   = "single"
	ScheduleBiweekly = "biweekly"
)

var biweeklyBaseDate = time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)

func IsHoliday(dateStr string) (int, error) {
	return IsHolidayWithSchedule(dateStr, ScheduleDouble)
}

func IsHolidayWithSchedule(dateStr, schedule string) (int, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0, fmt.Errorf("invalid date format: %w", err)
	}

	if schedule == "" {
		schedule = ScheduleDouble
	}

	if schedule != ScheduleDouble && schedule != ScheduleSingle && schedule != ScheduleBiweekly {
		return 0, fmt.Errorf("invalid schedule: %s", schedule)
	}

	if isOffDay, found := data.IsHolidayInData(dateStr); found {
		if isOffDay {
			return 1, nil
		}
		return 0, nil
	}

	weekday := date.Weekday()

	if weekday == time.Sunday {
		return 1, nil
	}

	if weekday == time.Saturday {
		switch schedule {
		case ScheduleDouble:
			return 1, nil
		case ScheduleSingle:
			return 0, nil
		default:
			if isBigWeek(date) {
				return 1, nil
			}
			return 0, nil
		}
	}

	return 0, nil
}

func isBigWeek(date time.Time) bool {
	days := int(date.Sub(biweeklyBaseDate).Hours() / 24)
	weekNum := days / 7
	return weekNum%2 == 0
}
