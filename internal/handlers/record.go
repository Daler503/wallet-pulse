package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"time"
	"wallet-pulse/internal/models"
	"wallet-pulse/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const userIDKey contextKey = "userID"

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

func generateSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (h *RecordHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := h.Repo.GetUserIDBySession(cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

func (h *RecordHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_ = h.Tpl.ExecuteTemplate(w, "register.html", nil)
		return
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Ошибка обработки пароля")
			return
		}

		err = h.Repo.CreateUser(email, string(hash))
		if err != nil {
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Пользователь с таким email уже существует")
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *RecordHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_ = h.Tpl.ExecuteTemplate(w, "login.html", nil)
		return
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, err := h.Repo.GetUserByEmail(email)
		if err != nil {
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверный email или пароль")
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверный email или пароль")
			return
		}

		sessionID := generateSessionID()
		expiresAt := time.Now().Add(24 * time.Hour)
		_ = h.Repo.CreateSession(sessionID, user.ID, expiresAt)

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Expires:  expiresAt,
			Path:     "/",
			HttpOnly: true,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *RecordHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = h.Repo.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *RecordHandler) Index(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)

	if r.Method == "GET" {
		categoryID := r.URL.Query().Get("category")
		dateFrom := r.URL.Query().Get("from")
		dateTo := r.URL.Query().Get("to")

		list, err := h.Repo.GetAll(userID, categoryID, dateFrom, dateTo)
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

		_ = h.Repo.Create(userID, price, item, day, categoryID)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func (h *RecordHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)

	if r.Method == "POST" {
		idStr := r.FormValue("id")
		id, _ := strconv.Atoi(idStr)
		_ = h.Repo.Delete(id, userID)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *RecordHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	_ = h.Tpl.ExecuteTemplate(w, "stats.html", nil)
}

func (h *RecordHandler) StatsByCategoryAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	stats, err := h.Repo.GetStatsByCategory(userID, dateFrom, dateTo)
	if err != nil {
		http.Error(w, "Ошибка расчёта статистики", http.StatusInternalServerError)
		return
	}

	if stats == nil {
		stats = []models.CategoryStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}

func (h *RecordHandler) StatsByMonthAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)
	year := r.URL.Query().Get("year")

	stats, err := h.Repo.GetStatsByMonth(userID, year)
	if err != nil {
		http.Error(w, "Ошибка расчёта статистики", http.StatusInternalServerError)
		return
	}

	if stats == nil {
		stats = []models.MonthStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}
