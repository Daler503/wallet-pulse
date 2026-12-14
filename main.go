package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Wallet Pulse: система учёта личных расходов запущена")
}

func main() {
	http.HandleFunc("/", homeHandler)
	fmt.Println("Сервер запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
