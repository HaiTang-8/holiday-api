package service

import (
	"fmt"
	"holiday-api/data"
	"time"
)

func IsHoliday(dateStr string) (int, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0, fmt.Errorf("invalid date format: %w", err)
	}

	if isOffDay, found := data.IsHolidayInData(dateStr); found {
		if isOffDay {
			return 1, nil
		}
		return 0, nil
	}

	weekday := date.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		return 1, nil
	}

	return 0, nil
}
