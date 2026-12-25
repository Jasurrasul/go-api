package main

import (
	"database/sql"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/go-sql-driver/mysql"
)

func main() {
	config := mysql.NewConfig()

	config.User = os.Getenv("DB_USER")
	config.Passwd = os.Getenv("DB_PASSWORD")
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
	)
	config.DBName = os.Getenv("DB_NAME")

	db, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		fmt.Fprintln(w, `<h1 style="color: yellow;">Hello from my API</h1>`)
	})

	http.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		var message string

		err := db.QueryRowContext(
			r.Context(),
			"SELECT message FROM messages ORDER BY id LIMIT 1",
		).Scan(&message)

		if err != nil {
			log.Println("Database query failed:", err)
			http.Error(w, "Database error", 500)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		fmt.Fprintf(w, `<h1 style="color: green;">%s</h1>`,
			html.EscapeString(message))
	})

	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
