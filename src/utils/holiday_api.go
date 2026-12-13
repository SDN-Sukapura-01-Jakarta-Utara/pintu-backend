package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

// HolidayResponse represents the API response structure
type HolidayResponse struct {
	IsSuccess bool      `json:"is_success"`
	Message   string    `json:"message"`
	Data      []Holiday `json:"data"`
}

// Holiday represents a single holiday entry
type Holiday struct {
	ID             int    `json:"id"`
	Date           string `json:"date"`
	DateFormatted  string `json:"date_formatted"`
	DayOfWeek      string `json:"day_of_week"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Year           int    `json:"year"`
	IsToday        bool   `json:"is_today"`
	IsUpcoming     bool   `json:"is_upcoming"`
	IsHoliday      bool   `json:"is_holiday"`
	IsJointHoliday bool   `json:"is_joint_holiday"`
	IsObservance   bool   `json:"is_observance"`
}

// HolidayCache stores holidays for a year
type HolidayCache struct {
	Year     int
	Holidays map[string]Holiday // key: YYYY-MM-DD
}

var cachedHolidays *HolidayCache

// GetIndonesianHolidays fetches Indonesian holidays for a given year from the API
func GetIndonesianHolidays(year int) (map[string]Holiday, error) {
	// Check if we have cached holidays for this year
	if cachedHolidays != nil && cachedHolidays.Year == year {
		return cachedHolidays.Holidays, nil
	}

	// API URL with year parameter
	apiURL := fmt.Sprintf("https://use.api.co.id/holidays/indonesia?year=%d", year)
	apiKey := "9q10bmdRRj9oFfLNjTXTr6cAmj96RC83t280mOQMWRQ32cifrR"

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create request
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request: %v", err)
	}

	// Add API key to header
	req.Header.Add("x-api-co-id", apiKey)

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal memanggil API hari libur: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca response: %v", err)
	}

	// Check status code
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API mengembalikan status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var holidayResp HolidayResponse
	if err := json.Unmarshal(body, &holidayResp); err != nil {
		return nil, fmt.Errorf("gagal parsing JSON: %v", err)
	}

	if !holidayResp.IsSuccess {
		return nil, fmt.Errorf("API mengembalikan is_success: false")
	}

	// Build holiday map - only include actual holidays (is_holiday: true or is_joint_holiday: true)
	holidayMap := make(map[string]Holiday)
	for _, holiday := range holidayResp.Data {
		// Only add if it's a public/national holiday or joint holiday (cuti bersama)
		if holiday.IsHoliday || holiday.IsJointHoliday {
			holidayMap[holiday.Date] = holiday
		}
	}

	// Cache the holidays
	cachedHolidays = &HolidayCache{
		Year:     year,
		Holidays: holidayMap,
	}

	return holidayMap, nil
}

// IsHoliday checks if a given date is a holiday
func IsHoliday(date time.Time, holidays map[string]Holiday) bool {
	dateStr := date.Format("2006-01-02")
	_, exists := holidays[dateStr]
	return exists
}

// IsWeekend checks if a given date is Saturday or Sunday
func IsWeekend(date time.Time) bool {
	weekday := date.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// GetHolidayLabel returns the label for a date (Minggu, Sabtu, or holiday name)
func GetHolidayLabel(date time.Time, holidays map[string]Holiday) string {
	weekday := date.Weekday()
	
	if weekday == time.Sunday {
		return "Minggu"
	}
	
	if weekday == time.Saturday {
		return "Sabtu"
	}
	
	dateStr := date.Format("2006-01-02")
	if holiday, exists := holidays[dateStr]; exists {
		return holiday.Name
	}
	
	return ""
}
