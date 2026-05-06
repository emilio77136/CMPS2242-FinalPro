package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// ───────────────────────── API ROUTES
	mux.HandleFunc("GET /api/holidays/current-month", app.currentMonth)
	mux.HandleFunc("GET /api/holidays/next-month", app.nextMonth)
	mux.HandleFunc("GET /api/holidays/occasions", app.occasions)
	mux.HandleFunc("GET /api/holidays/days", app.days)
	mux.HandleFunc("GET /api/holidays/today", app.today)
	mux.HandleFunc("GET /api/holidays/next", app.nextHoliday)
	mux.HandleFunc("GET /api/holidays/year", app.year)

	// ───────────────────────── STATIC FILES
	fs := http.FileServer(http.Dir("../../static"))

	// serve static assets correctly
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// ───────────────────────── ROOT FIX (IMPORTANT)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../../static/index.html")
	})

	return mux
}
