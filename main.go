package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Offer struct {
	ID            int       `json:"id"`
	Destination   string    `json:"destination"`
	Hotel         string    `json:"hotel"`
	Price         float64   `json:"price"`
	DepartureDate time.Time `json:"departure_date"`
	Nights        int       `json:"nights"`
}

func main() {
	var err error
	db, err = sql.Open("mysql", "travel:travelpass@tcp(localhost:3306)/travel?parseTime=true")
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Keine Verbindung zur Datenbank: ", err)
	}
	log.Println("Mit der Datenbank verbunden")

	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /offers", listOffersHandler)
	http.HandleFunc("GET /offers/{id}", getOfferHandler)

	log.Println("Server läuft auf http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func listOffersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, destination, hotel, price, departure_date, nights FROM offers ORDER BY departure_date")
	if err != nil {
		http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	offers := []Offer{}
	for rows.Next() {
		var o Offer
		if err := rows.Scan(&o.ID, &o.Destination, &o.Hotel, &o.Price, &o.DepartureDate, &o.Nights); err != nil {
			http.Error(w, "Fehler beim Lesen der Daten", http.StatusInternalServerError)
			return
		}
		offers = append(offers, o)
	}

	writeJSON(w, http.StatusOK, offers)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func getOfferHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id muss eine Zahl sein"})
		return
	}

	var o Offer
	err = db.QueryRow(
		"SELECT id, destination, hotel, price, departure_date, nights FROM offers WHERE id = ?", id,
	).Scan(&o.ID, &o.Destination, &o.Hotel, &o.Price, &o.DepartureDate, &o.Nights)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Angebot nicht gefunden"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Datenbankfehler"})
		return
	}

	writeJSON(w, http.StatusOK, o)
}
