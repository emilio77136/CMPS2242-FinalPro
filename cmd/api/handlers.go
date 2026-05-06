package main

import (
	"net/http"
	"time"
)

// ─────────────────────────────
// 1. CURRENT MONTH HOLIDAYS
// ─────────────────────────────
func (app *application) currentMonth(w http.ResponseWriter, r *http.Request) {

	now := time.Now()

	rows, err := app.db.Query(`
		SELECT day, date, year, occasion
		FROM holidays
		WHERE EXTRACT(MONTH FROM date) = $1
		  AND year = 2026
		ORDER BY date
	`, int(now.Month()))

	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)
		holidays = append(holidays, h)
	}

	app.writeJSON(w, 200, envelope{
		"current_month_holidays": holidays,
	}, nil)
}

// ─────────────────────────────
// 2. NEXT MONTH HOLIDAYS
// ─────────────────────────────
func (app *application) nextMonth(w http.ResponseWriter, r *http.Request) {

	now := time.Now()
	nextMonth := int(now.Month()) + 1

	rows, err := app.db.Query(`
		SELECT day, date, year, occasion
		FROM holidays
		WHERE EXTRACT(MONTH FROM date) = $1
		  AND year = 2026
		ORDER BY date
	`, nextMonth)

	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)
		holidays = append(holidays, h)
	}

	app.writeJSON(w, 200, envelope{
		"next_month_holidays": holidays,
	}, nil)
}

// ─────────────────────────────
// 3. OCCASIONS LIST
// ─────────────────────────────
func (app *application) occasions(w http.ResponseWriter, r *http.Request) {

	rows, err := app.db.Query(`
		SELECT DISTINCT occasion
		FROM holidays
		WHERE year = 2026
		ORDER BY occasion
	`)

	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var occasions []string

	for rows.Next() {
		var o string
		rows.Scan(&o)
		occasions = append(occasions, o)
	}

	app.writeJSON(w, 200, envelope{
		"occasions": occasions,
	}, nil)
}

// ─────────────────────────────
// 4. DAYS LIST
// ─────────────────────────────
func (app *application) days(w http.ResponseWriter, r *http.Request) {

	rows, err := app.db.Query(`
		SELECT DISTINCT day
		FROM holidays
		WHERE year = 2026
		ORDER BY day
	`)

	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var days []string

	for rows.Next() {
		var d string
		rows.Scan(&d)
		days = append(days, d)
	}

	app.writeJSON(w, 200, envelope{
		"days": days,
	}, nil)
}

// ─────────────────────────────
// 5. TODAY CHECK (IMPORTANT MARKS HERE)
// ─────────────────────────────
func (app *application) today(w http.ResponseWriter, r *http.Request) {

	today := time.Now().Format("2006-01-02")

	var h Holiday

	err := app.db.QueryRow(`
		SELECT day, date, year, occasion
		FROM holidays
		WHERE date = $1
	`, today).Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)

	// ❌ NOT A HOLIDAY
	if err != nil {
		app.writeJSON(w, 200, envelope{
			"is_holiday": false,
			"message":    "I know you need a break, but hold on a bit longer.",
		}, nil)
		return
	}

	// ✅ IS A HOLIDAY
	app.writeJSON(w, 200, envelope{
		"is_holiday": true,
		"holiday": map[string]any{
			"day":      h.Day,
			"date":     h.Date.Format("2006-01-02"),
			"occasion": h.Occasion,
		},
		"message": "Congratulations. You deserve a break.",
	}, nil)
}

// ─────────────────────────────
// 6. NEXT HOLIDAY AFTER TODAY
// ─────────────────────────────
func (app *application) nextHoliday(w http.ResponseWriter, r *http.Request) {

	today := time.Now().Format("2006-01-02")

	var h Holiday

	err := app.db.QueryRow(`
		SELECT day, date, year, occasion
		FROM holidays
		WHERE date > $1
		  AND year = 2026
		ORDER BY date ASC
		LIMIT 1
	`, today).Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)

	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, 200, envelope{
		"next_holiday": h,
	}, nil)
}

// ─────────────────────────────
// 7. FULL YEAR (2026 ONLY)
// ─────────────────────────────
func (app *application) year(w http.ResponseWriter, r *http.Request) {

	rows, err := app.db.Query(`
		SELECT day, date, year, occasion
		FROM holidays
		WHERE year = 2026
		ORDER BY date
	`)

	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)
		holidays = append(holidays, h)
	}

	app.writeJSON(w, 200, envelope{
		"holidays_2026": holidays,
	}, nil)
}
