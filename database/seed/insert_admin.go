package seed

import (
	"gorm.io/gorm"
	"log"
	"nshop/helpers"
	"nshop/models"
)

func InsertAdmin(db *gorm.DB) {
	var m models.Migration
	if err := db.Where("name = ?", "InsertAdmin").First(&m).Error; err != nil {

		pass, errr := helpers.SetHash("admin")
		if errr != nil {
			log.Fatal(errr)
		}

		var user models.User
		user.Name = "Admin"
		user.Role = "admin"
		user.Password = pass
		db.Create(&user)

		m.Name = "InsertAdmin"
		db.Create(&m)
	}
}
