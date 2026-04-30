package database

import (
	"database/sql"
	"fmt"

	beego "github.com/beego/beego/v2/server/web"
	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB initializes the database connection and creates tables
func InitDB() error {
	// Get database configuration from app.conf
	dbHost, _ := beego.AppConfig.String("db::db_host")
	dbPort, _ := beego.AppConfig.String("db::db_port")
	dbUser, _ := beego.AppConfig.String("db::db_user")
	dbPassword, _ := beego.AppConfig.String("db::db_password")
	dbName, _ := beego.AppConfig.String("db::db_name")

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return err
	}

	// Test the connection
	err = db.Ping()
	if err != nil {
		return err
	}

	DB = db
	fmt.Println("Database connection established successfully")

	// Create tables
	err = createTables()
	if err != nil {
		return err
	}

	return nil
}

// createTables creates the necessary database tables
func createTables() error {
	createTokenTableSQL := `
	CREATE TABLE IF NOT EXISTS token_records (
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) NOT NULL,
		hash VARCHAR(255) NOT NULL UNIQUE,
		expires_at TIMESTAMP NOT NULL,
		used BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(createTokenTableSQL)
	if err != nil {
		return err
	}

	fmt.Println("Token table created or already exists")
	return nil
}

// CloseDB closes the database connection
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
