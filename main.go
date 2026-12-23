package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		fmt.Fprintln(w, `<h1 style="color: blue;">Hello from my API</h1>`)
	})

	http.ListenAndServe(":8080", nil)
}
