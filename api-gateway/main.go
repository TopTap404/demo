package main

import (
	"database/sql"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// custom writer เพื่อดัก status code
type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// proxy พร้อม logging
func newProxy(target, service string) http.Handler {
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusResponseWriter{ResponseWriter: w, status: 200}
		start := time.Now()

		proxy.ServeHTTP(sw, r)

		// async log
		go logRequest(r, service, sw.status, time.Since(start))
	})
}

func logRequest(r *http.Request, service string, status int, duration time.Duration) {
	if db == nil {
		return
	}

	_, err := db.Exec(`
		INSERT INTO api_logs (service, method, path, status_code, duration_ms, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		service,
		r.Method,
		r.URL.Path,
		status,
		duration.Milliseconds(),
		time.Now(),
	)

	if err != nil {
		log.Println("insert log error:", err)
	}
}

// Connect MySQL
func initDB() {
	var err error

	dsn := "gameuser:gamepass@tcp(127.0.0.1:3306)/game_logs?parseTime=true"

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("cannot connect to mysql:", err)
	}

	log.Println("MySQL connected!")
}

// MAIN
func main() {
	initDB()

	configProxy := newProxy("http://localhost:8001", "config-service")
	itemProxy := newProxy("http://localhost:8002", "item-service")
	playerProxy := newProxy("http://localhost:8003", "player-service")

	// /api → ตัด prefix ออกก่อนส่งไป service จริง
	http.Handle("/api/config", http.StripPrefix("/api", configProxy))
	http.Handle("/api/config/", http.StripPrefix("/api", configProxy))

	http.Handle("/api/items", http.StripPrefix("/api", itemProxy))
	http.Handle("/api/items/", http.StripPrefix("/api", itemProxy))

	http.Handle("/api/players", http.StripPrefix("/api", playerProxy))
	http.Handle("/api/players/", http.StripPrefix("/api", playerProxy))

	// serve หน้าเว็บ Backoffice
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	log.Println("API Gateway running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
