package main

import (
	"github.com/mi-web-89/abrar-sholat/db/drivers"
	"github.com/mi-web-89/abrar-sholat/db/models"
	"github.com/mi-web-89/abrar-sholat/pkg/constant"
	"github.com/mi-web-89/abrar-sholat/pkg/utils"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	dbConfig := drivers.DBConfig{
		Username: utils.GetConfig(constant.DB_USERNAME),
		Password: utils.GetConfig(constant.DB_PASSWORD),
		Database: utils.GetConfig(constant.DB_NAME),
		Host:     utils.GetConfig(constant.DB_HOST),
		Port:     utils.GetConfig(constant.DB_PORT),
	}

	repository := dbConfig.InitDB()

	password, err := bcrypt.GenerateFromPassword([]byte(utils.GetConfig(constant.ADMIN_PASSWORD)), bcrypt.DefaultCost)

	if err != nil {
		log.Fatalf("failed to create admin password: %v\n", err)
	}

	record := models.User{
		Username: utils.GetConfig(constant.ADMIN_USERNAME),
		Email:    utils.GetConfig(constant.ADMIN_EMAIL),
		Password: string(password),
		Address:  utils.GetConfig(constant.ADMIN_ADDRESS),
		Role:     models.Admin,
	}

	if err := repository.Create(&record).Error; err != nil {
		log.Fatalf("failed to create admin: %v\n", err)
	}

	log.Println("admin created successfully")
}
