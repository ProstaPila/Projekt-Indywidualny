package initializers

import "api-handler/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}
