package main

import (
	"backend/database"
	_ "backend/routers"
	"backend/logger"
	"log"

	beego "github.com/beego/beego/v2/server/web"
	cors "github.com/beego/beego/v2/server/web/filter/cors"
)

func main() {
	// init logger (file + terminal)
	if err := logger.Init("logs/verification.log"); err != nil {
		log.Printf("failed to init logger: %v", err)
	}
	defer logger.Close()

	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// Enable CORS so the frontend (running on a different port) can call the API
	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Authorization", "Content-Type"},
	}))

	beego.Run()
}
