package migration

import (
	"log"
	"parcelkeeper/database"
	"parcelkeeper/models"
)

func Migrate() {
	err := database.DB.AutoMigrate(&models.Parcel{})
	if err != nil {
		log.Fatal("failed to migrate database: " + err.Error())
	}
}
