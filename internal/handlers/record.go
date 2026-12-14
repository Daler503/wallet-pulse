package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"wallet-pulse/internal/models"
	"wallet-pulse/internal/repository"
)

type RecordHandler struct {
	Repo *repository.RecordRepository
	Tpl  *template.Template
}

type IndexPageData struct {
	Records          []models.Record
	Categories       []models.Category
	SelectedCategory string
	DateFrom         string
	DateTo           string
}

func NewRecordHandler(repo *repository.RecordRepository, tpl *template.Template) *RecordHandler {
	return &RecordHandler{Repo: repo, Tpl: tpl}
}

func (h *RecordHandler) Index(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		categoryID := r.URL.Query().Get("category")
		dateFrom := r.URL.Query().Get("from")
		dateTo := r.URL.Query().Get("to")

		list, err := h.Repo.GetAll(categoryID, dateFrom, dateTo)
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}

		categories, err := h.Repo.GetAllCategories()
		if err != nil {
			http.Error(w, "Ошибка загрузки категорий", http.StatusInternalServerError)
			return
		}

		data := IndexPageData{
			Records:          list,
			Categories:       categories,
			SelectedCategory: categoryID,
			DateFrom:         dateFrom,
			DateTo:           dateTo,
		}

		_ = h.Tpl.ExecuteTemplate(w, "layout.html", data)
		return
	}

	if r.Method == "POST" {
		priceStr := r.FormValue("price")
		item := r.FormValue("item")
		day := r.FormValue("day")
		catIDStr := r.FormValue("category_id")

		price, _ := strconv.ParseFloat(priceStr, 64)
		categoryID, _ := strconv.Atoi(catIDStr)

		_ = h.Repo.Create(price, item, day, categoryID)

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
