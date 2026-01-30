package models

import "time"

type Cart struct {
	ID uint64 `gorm:"primary_key;auto_increment"`

	CartItem []CartItem `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE;"`

	TotalPrice float64

	CreatedAt time.Time
	UpdatedAt time.Time
}
