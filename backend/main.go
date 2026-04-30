package main

import (
	"backend/database"
	_ "backend/routers"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	// Initialize database
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	beego.Run()
}

