package models

type User struct {
	ID           int
	Email        string
	PasswordHash string
}

type Category struct {
	ID   int
	Name string
}

type Record struct {
	ID           int
	UserID       int
	Price        float64
	Item         string
	Day          string
	CategoryID   int
	CategoryName string
}

type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}
