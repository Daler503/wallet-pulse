package models

type Category struct {
	ID   int
	Name string
}

type Record struct {
	ID           int
	Price        float64
	Item         string
	Day          string
	CategoryID   int
	CategoryName string
}
