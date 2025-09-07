package entity

import "time"

type Currency struct {
	CharCode string    `gorm:"primaryKey"` // Код валюты
	Date     time.Time `gorm:"primaryKey"` // Дата курса
	Nominal  int
	Name     string
	Value    float64
	Previous float64
}
