package main

import (
	"api/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	conStr := `postgresql://smol_dorogi_user:2A6BoMVwEEITTeov5ousvsXtfwAkQyIO@dpg-d37v3m6mcj7s73fubtlg-a.singapore-postgres.render.com/smol_dorogi`

	db, err := gorm.Open(postgres.Open(conStr), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе:", err)
	}

	fmt.Println("Успешно подключено к БД")

	err = db.AutoMigrate(&models.User{}, &models.Product{})
	if err != nil {
		log.Fatal("Не удалось запустить миграции:", err)
	}
	fmt.Println("Успешно запущены миграции")
}
