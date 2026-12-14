package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type Record struct {
	ID    int
	Price float64
	Item  string
	Day   string
}

var records []Record
var nextID = 1
var tpl *template.Template

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_ = tpl.ExecuteTemplate(w, "layout.html", records)
		return
	}

	if r.Method == "POST" {
		priceStr := r.FormValue("price")
		item := r.FormValue("item")
		day := r.FormValue("day")

		price, _ := strconv.ParseFloat(priceStr, 64)

		rec := Record{
			ID:    nextID,
			Price: price,
			Item:  item,
			Day:   day,
		}
		nextID++
		records = append(records, rec)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func removeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		idStr := r.FormValue("id")
		id, _ := strconv.Atoi(idStr)

		var updated []Record
		for _, rec := range records {
			if rec.ID != id {
				updated = append(updated, rec)
			}
		}
		records = updated
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	tpl = template.Must(template.ParseGlob("views/*.html"))

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/remove", removeHandler)

	fmt.Println("Сервер второго этапа запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
