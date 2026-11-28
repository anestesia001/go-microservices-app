package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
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
	mux.HandleFunc("GET /orders", list)
	mux.HandleFunc("GET /orders/{id}", get)
	mux.HandleFunc("POST /orders", create)
	log.Print("Listening on :8080")
	log.Fatal((&http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}).ListenAndServe())
}

type Order struct {
	ID        int64 `json:"id"`
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
	Total     int64 `json:"total"`
}

func list(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(), "SELECT id,product_id,quantity,total FROM orders ORDER BY id")
	if err != nil {
		dbError(w, err)
		return
	}
	defer rows.Close()
	items := []Order{}
	for rows.Next() {
		var v Order
		if err := rows.Scan(&v.ID, &v.ProductID, &v.Quantity, &v.Total); err != nil {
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
	var v Order
	err = db.QueryRowContext(r.Context(), "SELECT id,product_id,quantity,total FROM orders WHERE id=$1", id).Scan(&v.ID, &v.ProductID, &v.Quantity, &v.Total)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 200, v)
}
func create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)
	var v Order
	if json.NewDecoder(r.Body).Decode(&v) != nil || v.ProductID <= 0 || v.Quantity <= 0 || v.Quantity > 10000 {
		fail(w, 400, "invalid order")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", fmt.Sprintf("%s/products/%d", os.Getenv("PRODUCT_SERVICE_URL"), v.ProductID), nil)
	if err != nil {
		fail(w, 502, "invalid upstream request")
		return
	}
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		fail(w, 503, "product service unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		fail(w, 404, "product not found")
		return
	}
	if resp.StatusCode != 200 {
		fail(w, 502, "product service error")
		return
	}
	var product struct {
		Price int64 `json:"price"`
	}
	if json.NewDecoder(resp.Body).Decode(&product) != nil || product.Price <= 0 || product.Price > 1000000000 {
		fail(w, 502, "invalid product response")
		return
	}
	v.Total = product.Price * v.Quantity
	err = db.QueryRowContext(r.Context(), "INSERT INTO orders(product_id,quantity,total) VALUES($1,$2,$3) RETURNING id", v.ProductID, v.Quantity, v.Total).Scan(&v.ID)
	if err != nil {
		dbError(w, err)
		return
	}
	respond(w, 201, v)
}
