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
