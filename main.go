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
		price REAL,
		item TEXT,
		day TEXT,
		category_id INTEGER,
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);`)
	if err != nil {
		fmt.Println(err)
		return
	}

	tpl := template.Must(template.ParseGlob("views/*.html"))

	repo := repository.NewRecordRepository(db)
	h := handlers.NewRecordHandler(repo, tpl)

	http.HandleFunc("/", h.Index)
	http.HandleFunc("/remove", h.Remove)

	fmt.Println("Сервер четвертого этапа запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
