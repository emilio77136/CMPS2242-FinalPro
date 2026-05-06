package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	log.Println("SERVER ERROR:", err)

	app.writeJSON(w, http.StatusInternalServerError, envelope{
		"error": "internal server error",
	}, nil)
}

func (app *application) notFound(w http.ResponseWriter) {
	app.writeJSON(w, http.StatusNotFound, envelope{
		"error": "not found",
	}, nil)
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	app.writeJSON(w, http.StatusBadRequest, envelope{
		"error": msg,
	}, nil)
}
