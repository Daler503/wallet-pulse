package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"wallet-pulse/internal/handlers"
	"wallet-pulse/internal/repository"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "wallet.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sessions (
		session_id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		expires_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	INSERT OR IGNORE INTO categories (name) VALUES 
		('Еда'),
		('Транспорт'),
		('Жильё'),
		('Развлечения'),
		('Прочее');

	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		price REAL,
		item TEXT,
		day TEXT,
		category_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);`)
	if err != nil {
		fmt.Println(err)
		return
	}

	tpl := template.Must(template.ParseGlob("views/*.html"))

	repo := repository.NewRecordRepository(db)
	h := handlers.NewRecordHandler(repo, tpl)

	http.HandleFunc("/register", h.Register)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/logout", h.Logout)
	http.HandleFunc("/", h.AuthMiddleware(h.Index))
	http.HandleFunc("/remove", h.AuthMiddleware(h.Remove))
	http.HandleFunc("/stats", h.AuthMiddleware(h.StatsPage))
	http.HandleFunc("/api/stats/by-category", h.AuthMiddleware(h.StatsByCategoryAPI))
	http.HandleFunc("/api/stats/by-month", h.AuthMiddleware(h.StatsByMonthAPI))

	fmt.Println("Сервер шестого этапа запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
