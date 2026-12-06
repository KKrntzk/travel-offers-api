package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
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
	http.HandleFunc("POST /offers", createOfferHandler)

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

type createOfferRequest struct {
	Destination   string  `json:"destination"`
	Hotel         string  `json:"hotel"`
	Price         float64 `json:"price"`
	DepartureDate string  `json:"departure_date"`
	Nights        int     `json:"nights"`
}

func createOfferHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Body einlesen (max. 1 MB)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req createOfferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültiges JSON"})
		return
	}

	// 2. Validieren
	req.Destination = strings.TrimSpace(req.Destination)
	req.Hotel = strings.TrimSpace(req.Hotel)
	if req.Destination == "" || req.Hotel == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "destination und hotel dürfen nicht leer sein"})
		return
	}
	if req.Price <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "price muss größer als 0 sein"})
		return
	}
	if req.Nights <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nights muss größer als 0 sein"})
		return
	}
	date, err := time.Parse("2006-01-02", req.DepartureDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "departure_date muss das Format YYYY-MM-DD haben"})
		return
	}

	// 3. Einfügen (Platzhalter verhindern SQL-Injection)
	res, err := db.Exec(
		"INSERT INTO offers (destination, hotel, price, departure_date, nights) VALUES (?, ?, ?, ?, ?)",
		req.Destination, req.Hotel, req.Price, date, req.Nights,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Datenbankfehler"})
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Datenbankfehler"})
		return
	}

	// 4. 201 mit dem angelegten Angebot
	writeJSON(w, http.StatusCreated, Offer{
		ID:            int(id),
		Destination:   req.Destination,
		Hotel:         req.Hotel,
		Price:         req.Price,
		DepartureDate: date,
		Nights:        req.Nights,
	})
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
