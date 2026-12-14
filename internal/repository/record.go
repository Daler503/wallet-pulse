package repository

import (
	"database/sql"
	"wallet-pulse/internal/models"
)

type RecordRepository struct {
	db *sql.DB
}

func NewRecordRepository(db *sql.DB) *RecordRepository {
	return &RecordRepository{db: db}
}

func (r *RecordRepository) GetAllCategories() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *RecordRepository) GetAll(categoryID string, dateFrom string, dateTo string) ([]models.Record, error) {
	query := `
		SELECT r.id, r.price, r.item, r.day, r.category_id, c.name
		FROM records r
		JOIN categories c ON r.category_id = c.id
		WHERE 1=1
	`
	var args []any

	if categoryID != "" {
		query += " AND r.category_id = ?"
		args = append(args, categoryID)
	}
	if dateFrom != "" {
		query += " AND r.day >= ?"
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += " AND r.day <= ?"
		args = append(args, dateTo)
	}

	query += " ORDER BY r.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Record
	for rows.Next() {
		var rec models.Record
		err := rows.Scan(&rec.ID, &rec.Price, &rec.Item, &rec.Day, &rec.CategoryID, &rec.CategoryName)
		if err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, nil
}

func (r *RecordRepository) Create(price float64, item string, day string, categoryID int) error {
	_, err := r.db.Exec(
		"INSERT INTO records (price, item, day, category_id) VALUES (?, ?, ?, ?)",
		price, item, day, categoryID,
	)
	return err
}

func (r *RecordRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM records WHERE id = ?", id)
	return err
}
