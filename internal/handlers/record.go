package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"wallet-pulse/internal/repository"
)

type RecordHandler struct {
	Repo *repository.RecordRepository
	Tpl  *template.Template
}

func NewRecordHandler(repo *repository.RecordRepository, tpl *template.Template) *RecordHandler {
	return &RecordHandler{Repo: repo, Tpl: tpl}
}

func (h *RecordHandler) Index(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		list, err := h.Repo.GetAll()
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}
		_ = h.Tpl.ExecuteTemplate(w, "layout.html", list)
		return
	}

	if r.Method == "POST" {
		priceStr := r.FormValue("price")
		item := r.FormValue("item")
		day := r.FormValue("day")

		price, _ := strconv.ParseFloat(priceStr, 64)
		_ = h.Repo.Create(price, item, day)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func (h *RecordHandler) Remove(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		idStr := r.FormValue("id")
		id, _ := strconv.Atoi(idStr)
		_ = h.Repo.Delete(id)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
