package core

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"log"
	"nshop/database/seed"
	"nshop/models"
)

var DB *gorm.DB

func DbConnection() {
	db, err := gorm.Open(sqlite.Open("nshop_v1.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	DB = db

	migration()
	seeders()

	// dropTables()
}

func migration() {

	err := DB.AutoMigrate(
		&models.Migration{},
		&models.User{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
	)

	if err != nil {
		log.Fatal(err)
	}
}

func seeders() {
	seed.InsertAdmin(DB)
}

func dropTables() {
	err := DB.Migrator().DropTable(
		&models.Migration{},
		&models.User{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
	)

	if err != nil {
		log.Fatal(err)
	}
}
