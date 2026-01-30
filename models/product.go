package models

import (
	"time"
)

type Product struct {
	ID          uint    `gorm:"primary_key;AUTO_INCREMENT"`
	Name        string  `gorm:"type:varchar(50);not null"`
	Price       float64 `gorm:"not null"`
	Quantity    uint64  `gorm:"default:1"`                 // soni
	Unit        string  `gorm:"type:varchar(50);not null"` // kg, litr, dona
	Description string  `gorm:"type:text;null"`
	Image       string  `gorm:"type:text;not null"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
