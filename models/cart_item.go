package models

type CartItem struct {
	ID uint64 `gorm:"primary_key;auto_increment"`

	CartID uint64

	ProductID uint64
	Product   Product `gorm:"foreignkey:ProductID"`

	Quantity uint64  `gorm:"not null"`
	Price    float64 `gorm:"not null"`

	Total float64 `gorm:"-"`
}
