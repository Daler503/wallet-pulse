package repository

import (
	"database/sql"
	"time"
	"wallet-pulse/internal/models"
)

type RecordRepository struct {
	db *sql.DB
}

func NewRecordRepository(db *sql.DB) *RecordRepository {
	return &RecordRepository{db: db}
}

func (r *RecordRepository) CreateUser(email string, passwordHash string) error {
	_, err := r.db.Exec("INSERT INTO users (email, password_hash) VALUES (?, ?)", email, passwordHash)
	return err
}

func (r *RecordRepository) GetUserByEmail(email string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash)
	return u, err
}

func (r *RecordRepository) CreateSession(sessionID string, userID int, expiresAt time.Time) error {
	_, err := r.db.Exec(
		"INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, userID, expiresAt.Format(time.RFC3339),
	)
	return err
}

func (r *RecordRepository) GetUserIDBySession(sessionID string) (int, error) {
	var userID int
	var expiresStr string

	err := r.db.QueryRow("SELECT user_id, expires_at FROM sessions WHERE session_id = ?", sessionID).
		Scan(&userID, &expiresStr)
	if err != nil {
		return 0, err
	}

	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil || time.Now().After(expiresAt) {
		_ = r.DeleteSession(sessionID)
		return 0, sql.ErrNoRows
	}

	return userID, nil
}

func (r *RecordRepository) DeleteSession(sessionID string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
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

func (r *RecordRepository) CategoryExists(categoryID int) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM categories WHERE id = ?", categoryID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *RecordRepository) GetAll(userID int, categoryID string, dateFrom string, dateTo string) ([]models.Record, error) {
	query := `
		SELECT r.id, r.user_id, r.price, r.item, r.day, r.category_id, c.name
		FROM records r
		JOIN categories c ON r.category_id = c.id
		WHERE r.user_id = ?
	`
	args := []any{userID}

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
		err := rows.Scan(&rec.ID, &rec.UserID, &rec.Price, &rec.Item, &rec.Day, &rec.CategoryID, &rec.CategoryName)
		if err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, nil
}

func (r *RecordRepository) Create(userID int, price float64, item string, day string, categoryID int) error {
	_, err := r.db.Exec(
		"INSERT INTO records (user_id, price, item, day, category_id) VALUES (?, ?, ?, ?, ?)",
		userID, price, item, day, categoryID,
	)
	return err
}

func (r *RecordRepository) Delete(id int, userID int) error {
	res, err := r.db.Exec("DELETE FROM records WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *RecordRepository) GetStatsByCategory(userID int, dateFrom string, dateTo string) ([]models.CategoryStat, error) {
	query := `
		SELECT c.name, SUM(r.price)
		FROM records r
		JOIN categories c ON r.category_id = c.id
		WHERE r.user_id = ?
	`
	args := []any{userID}

	if dateFrom != "" {
		query += " AND r.day >= ?"
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += " AND r.day <= ?"
		args = append(args, dateTo)
	}

	query += " GROUP BY c.name ORDER BY SUM(r.price) DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Category, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

func (r *RecordRepository) GetStatsByMonth(userID int, year string) ([]models.MonthStat, error) {
	query := `
		SELECT substr(r.day, 1, 7) AS month, SUM(r.price)
		FROM records r
		WHERE r.user_id = ?
	`
	args := []any{userID}

	if year != "" {
		query += " AND substr(r.day, 1, 4) = ?"
		args = append(args, year)
	}

	query += " GROUP BY month ORDER BY month ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.MonthStat
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}
