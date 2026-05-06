package main

import "time"

type envelope map[string]any

type Holiday struct {
	ID       int       `json:"id"`
	Day      string    `json:"day"`
	Date     time.Time `json:"date"`
	Year     int       `json:"year"`
	Occasion string    `json:"occasion"`
}
