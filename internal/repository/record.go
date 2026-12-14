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

func (r *RecordRepository) GetAll() ([]models.Record, error) {
	rows, err := r.db.Query("SELECT id, price, item, day FROM records ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Record
	for rows.Next() {
		var rec models.Record
		if err := rows.Scan(&rec.ID, &rec.Price, &rec.Item, &rec.Day); err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, nil
}

func (r *RecordRepository) Create(price float64, item string, day string) error {
	_, err := r.db.Exec("INSERT INTO records (price, item, day) VALUES (?, ?, ?)", price, item, day)
	return err
}

func (r *RecordRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM records WHERE id = ?", id)
	return err
}
