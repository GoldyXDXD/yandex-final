package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("no repeat condition")
	}
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("incorrect date: %w", err)
	}

	parts := strings.Split(repeat, " ")
	switch parts[0] {
	case "d":
		return nextDaily(now, date, parts)
	case "y":
		return nextYearly(now, date, parts)
	case "w":
		return nextWeekly(now, date, parts)
	case "m":
		return nextMonthly(now, date, parts)
	default:
		return "", fmt.Errorf("incorrect repeat format: %s", repeat)
	}
}

func nextDaily(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("incorrect day interval")
	}
	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > 400 {
		return "", fmt.Errorf("incorrect day interval")
	}
	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextYearly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", fmt.Errorf("incorrect year interval")
	}
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func weekdayNumber(date time.Time) int {
	wd := int(date.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

func nextWeekly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 || parts[1] == "" {
		return "", fmt.Errorf("incorrect week interval")
	}
	var days [8]bool
	for _, s := range strings.Split(parts[1], ",") {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 7 {
			return "", fmt.Errorf("incorrect day of week: %s", s)
		}
		days[n] = true
	}

	checked := 0
	for {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		checked++
		if checked > 366*2 {
			return "", fmt.Errorf("не удалось вычислить следующую дату")
		}
		if days[weekdayNumber(date)] {
			return date.Format(DateFormat), nil
		}
	}
}

func daysInMonth(date time.Time) int {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
}

func nextMonthly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 && len(parts) != 3 {
		return "", fmt.Errorf("неверный формат правила m")
	}
	if parts[1] == "" {
		return "", fmt.Errorf("не указаны дни месяца")
	}

	var days [32]bool
	last := false
	preLast := false
	for _, s := range strings.Split(parts[1], ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return "", fmt.Errorf("недопустимый день месяца: %s", s)
		}
		switch {
		case n >= 1 && n <= 31:
			days[n] = true
		case n == -1:
			last = true
		case n == -2:
			preLast = true
		default:
			return "", fmt.Errorf("недопустимый день месяца: %s", s)
		}
	}

	allMonths := len(parts) == 2
	var months [13]bool
	if !allMonths {
		if parts[2] == "" {
			return "", fmt.Errorf("не указаны месяцы")
		}
		for _, s := range strings.Split(parts[2], ",") {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 12 {
				return "", fmt.Errorf("недопустимый месяц: %s", s)
			}
			months[n] = true
		}
	}

	checked := 0
	for {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		checked++
		if checked > 366*2 {
			return "", fmt.Errorf("не удалось вычислить следующую дату")
		}
		if !allMonths && !months[int(date.Month())] {
			continue
		}
		d := date.Day()
		if days[d] {
			return date.Format(DateFormat), nil
		}
		dim := daysInMonth(date)
		if last && d == dim {
			return date.Format(DateFormat), nil
		}
		if preLast && d == dim-1 {
			return date.Format(DateFormat), nil
		}
	}
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		parsed, err := time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректная дата now", http.StatusBadRequest)
			return
		}
		now = parsed
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}
