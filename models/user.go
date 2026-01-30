package models

import "time"

type User struct {
	ID uint `gorm:"primary_key;AUTO_INCREMENT"`

	Name string `gorm:"size:30;not null;"`

	Role     string `gorm:"size:30;not null;"`
	Password string `gorm:"size:500;not null;"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
