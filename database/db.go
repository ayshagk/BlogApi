package database

import (
	"blogAPI/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Db *gorm.DB

func InitDB(){
	connStr := "user=postgres host=localhost password=password dbname=blog sslmode=disable"

var err error
Db, err = gorm.Open(postgres.Open(connStr), &gorm.Config{})
if err != nil{
	panic(err)
}
//migarte table
err = Db.AutoMigrate(&models.User{}, &models.Post{})
if err != nil{
	log.Fatal("error migrating table", err)
}
}
//this file does :