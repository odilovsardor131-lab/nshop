package models

import "time"

type Migration struct {
	ID        uint      `gorm:"primary_key;AUTO_INCREMENT"`
	Name      string    `gorm:"type:varchar(255);not null;unique"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}
