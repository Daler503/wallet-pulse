package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
	"wallet-pulse/internal/models"
	"wallet-pulse/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type ctxKey string

const uidKey ctxKey = "userID"

type RecordHandler struct {
	Repo   *repository.RecordRepository
	Tpl    *template.Template
	Secret string
}

type HomeViewData struct {
	Records          []models.Record
	Categories       []models.Category
	SelectedCategory string
	DateFrom         string
	DateTo           string
	ErrText          string
	ValPrice         string
	ValItem          string
	ValDay           string
	ValCatID         int
}

func NewRecordHandler(repo *repository.RecordRepository, tpl *template.Template, secret string) *RecordHandler {
	return &RecordHandler{Repo: repo, Tpl: tpl, Secret: secret}
}

func (h *RecordHandler) makeToken(userID int) string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	raw := fmt.Sprintf("%d:%s", userID, hex.EncodeToString(buf))
	mac := hmac.New(sha256.New, []byte(h.Secret))
	_, _ = mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil))
}

func (h *RecordHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		uid, err := h.Repo.GetUserIDBySession(c.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), uidKey, uid)
		next(w, r.WithContext(ctx))
	}
}

func (h *RecordHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = h.Tpl.ExecuteTemplate(w, "register.html", nil)
		return
	}

	if r.Method == http.MethodPost {
		mail := strings.TrimSpace(r.FormValue("email"))
		pass := r.FormValue("password")

		if mail == "" || !strings.Contains(mail, "@") {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Укажите корректный email")
			return
		}

		if len(pass) < 6 {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Пароль должен содержать минимум 6 символов")
			return
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}

		if err := h.Repo.CreateUser(mail, string(hashed)); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Такой email уже зарегистрирован")
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *RecordHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = h.Tpl.ExecuteTemplate(w, "login.html", nil)
		return
	}

	if r.Method == http.MethodPost {
		mail := strings.TrimSpace(r.FormValue("email"))
		pass := r.FormValue("password")

		if mail == "" || pass == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Заполните все поля")
			return
		}

		u, err := h.Repo.GetUserByEmail(mail)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверные данные для входа")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass)); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверные данные для входа")
			return
		}

		sid := h.makeToken(u.ID)
		exp := time.Now().Add(24 * time.Hour)
		if err := h.Repo.CreateSession(sid, u.ID, exp); err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sid,
			Expires:  exp,
			Path:     "/",
			HttpOnly: true,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *RecordHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session_id"); err == nil {
		_ = h.Repo.DeleteSession(c.Value)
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
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		_ = h.Tpl.ExecuteTemplate(w, "404.html", nil)
		return
	}

	uid := r.Context().Value(uidKey).(int)

	if r.Method == http.MethodGet {
		catID := r.URL.Query().Get("category")
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")

		items, err := h.Repo.GetAll(uid, catID, from, to)
		if err != nil {
			http.Error(w, "Ошибка чтения базы", http.StatusInternalServerError)
			return
		}

		cats, err := h.Repo.GetAllCategories()
		if err != nil {
			http.Error(w, "Ошибка чтения категорий", http.StatusInternalServerError)
			return
		}

		viewData := HomeViewData{
			Records:          items,
			Categories:       cats,
			SelectedCategory: catID,
			DateFrom:         from,
			DateTo:           to,
		}

		_ = h.Tpl.ExecuteTemplate(w, "layout.html", viewData)
		return
	}

	if r.Method == http.MethodPost {
		priceRaw := strings.TrimSpace(r.FormValue("price"))
		itemText := strings.TrimSpace(r.FormValue("item"))
		dayText := strings.TrimSpace(r.FormValue("day"))
		catRaw := r.FormValue("category_id")

		priceVal, errPrice := strconv.ParseFloat(priceRaw, 64)
		catVal, errCat := strconv.Atoi(catRaw)

		var msg string
		if errPrice != nil || priceVal <= 0 {
			msg = "Сумма должна быть больше нуля"
		} else if itemText == "" {
			msg = "Укажите название покупки"
		} else if _, err := time.Parse("2006-01-02", dayText); err != nil {
			msg = "Выберите корректную дату"
		} else if errCat != nil {
			msg = "Некорректная категория"
		} else {
			ok, err := h.Repo.CategoryExists(catVal)
			if err != nil {
				http.Error(w, "Ошибка проверки категории", http.StatusInternalServerError)
				return
			}
			if !ok {
				msg = "Такой категории нет"
			}
		}

		if msg != "" {
			items, _ := h.Repo.GetAll(uid, "", "", "")
			cats, _ := h.Repo.GetAllCategories()

			w.WriteHeader(http.StatusBadRequest)
			viewData := HomeViewData{
				Records:    items,
				Categories: cats,
				ErrText:    msg,
				ValPrice:   priceRaw,
				ValItem:    itemText,
				ValDay:     dayText,
				ValCatID:   catVal,
			}
			_ = h.Tpl.ExecuteTemplate(w, "layout.html", viewData)
			return
		}

		if err := h.Repo.Create(uid, priceVal, itemText, dayText, catVal); err != nil {
			http.Error(w, "Не удалось сохранить запись", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
}

func (h *RecordHandler) Remove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	uid := r.Context().Value(uidKey).(int)
	recID, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || recID <= 0 {
		http.Error(w, "Неверный идентификатор", http.StatusBadRequest)
		return
	}

	err = h.Repo.Delete(recID, uid)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Запись не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка при удалении", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *RecordHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(uidKey).(int)

	items, err := h.Repo.GetAll(uid, "", "", "")
	if err != nil {
		http.Error(w, "Ошибка выгрузки данных", http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("expenses_%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	writer.Comma = ';'
	defer writer.Flush()

	_ = writer.Write([]string{"ID", "Сумма", "Категория", "Описание", "Дата"})

	for _, rec := range items {
		row := []string{
			strconv.Itoa(rec.ID),
			fmt.Sprintf("%.2f", rec.Price),
			rec.CategoryName,
			rec.Item,
			rec.Day,
		}
		_ = writer.Write(row)
	}
}

func (h *RecordHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	_ = h.Tpl.ExecuteTemplate(w, "stats.html", nil)
}

func (h *RecordHandler) StatsByCategoryAPI(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(uidKey).(int)
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	res, err := h.Repo.GetStatsByCategory(uid, from, to)
	if err != nil {
		http.Error(w, "Ошибка статистики", http.StatusInternalServerError)
		return
	}

	if res == nil {
		res = []models.CategoryStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

func (h *RecordHandler) StatsByMonthAPI(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value(uidKey).(int)
	yr := r.URL.Query().Get("year")

	res, err := h.Repo.GetStatsByMonth(uid, yr)
	if err != nil {
		http.Error(w, "Ошибка статистики", http.StatusInternalServerError)
		return
	}

	if res == nil {
		res = []models.MonthStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}
