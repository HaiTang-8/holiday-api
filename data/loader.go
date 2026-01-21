package data

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Day struct {
	Name     string `json:"name"`
	Date     string `json:"date"`
	IsOffDay bool   `json:"isOffDay"`
}

type HolidayData struct {
	Days []Day `json:"days"`
}

var (
	holidayMap = make(map[string]bool)
	mu         sync.RWMutex
)

func fetchYearData(year int) ([]Day, error) {
	url := fmt.Sprintf("https://cdn.jsdelivr.net/gh/NateScarlet/holiday-cn@master/%d.json", year)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch %d data failed: %w", year, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %d data failed: status %d", year, resp.StatusCode)
	}

	var data HolidayData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode %d data failed: %w", year, err)
	}

	return data.Days, nil
}

func LoadHolidayData(years []int) error {
	mu.Lock()
	defer mu.Unlock()

	for _, year := range years {
		days, err := fetchYearData(year)
		if err != nil {
			return err
		}
		for _, day := range days {
			holidayMap[day.Date] = day.IsOffDay
		}
	}

	return nil
}

func IsHolidayInData(date string) (isOffDay bool, found bool) {
	mu.RLock()
	defer mu.RUnlock()
	isOffDay, found = holidayMap[date]
	return
}

func GetDynamicYears() []int {
	year := time.Now().Year()
	return []int{year - 1, year, year + 1}
}

func StartScheduledUpdate() {
	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		for range ticker.C {
			years := GetDynamicYears()
			if err := LoadHolidayData(years); err != nil {
				log.Printf("Scheduled update failed: %v", err)
			} else {
				log.Printf("Holiday data updated for years: %v", years)
			}
		}
	}()
}
