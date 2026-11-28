package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	respond(w, status, map[string]string{"error": msg})
}
func dbError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "not found")
		return
	}
	log.Print(err)
	fail(w, 500, "database error")
}
func idFrom(r *http.Request) (int64, error) { return strconv.ParseInt(r.PathValue("id"), 10, 64) }
func main() {
	var err error
	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			fail(w, 503, "database unavailable")
			return
		}
		respond(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /products", list)
	mux.HandleFunc("GET /products/{id}", get)
	mux.HandleFunc("POST /products", create)
	log.Print("Listening on :8080")
	log.Fatal((&http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}).ListenAndServe())
}

type Product struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

func list(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(), "SELECT id,name,price FROM products ORDER BY id")
	if err != nil {
		dbError(w, err)
		return
	}
	defer rows.Close()
	items := []Product{}
	for rows.Next() {
		var v Product
		if err := rows.Scan(&v.ID, &v.Name, &v.Price); err != nil {
			dbError(w, err)
			return
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		dbError(w, err)
		return
	}
	respond(w, 200, items)
}
func get(w http.ResponseWriter, r *http.Request) {
	id, err := idFrom(r)
	if err != nil || id <= 0 {
		fail(w, 400, "invalid id")
		return
	}
	var v Product
	err = db.QueryRowContext(r.Context(), "SELECT id,name,price FROM products WHERE id=$1", id).Scan(&v.ID, &v.Name, &v.Price)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 200, v)
}
func create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)
	var v Product
	if json.NewDecoder(r.Body).Decode(&v) != nil || v.Name == "" || v.Price <= 0 || v.Price > 1000000000 {
		fail(w, 400, "invalid product")
		return
	}
	err := db.QueryRowContext(r.Context(), "INSERT INTO products(name,price) VALUES($1,$2) RETURNING id", v.Name, v.Price).Scan(&v.ID)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 201, v)
}
