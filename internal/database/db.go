package database

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	os.MkdirAll("./data", 0755)

	var err error
	DB, err = sql.Open("sqlite", "./data/app.db?_journal=WAL&_timeout=5000")
	if err != nil {
		log.Fatal("Ошибка открытия БД:", err)
	}
	DB.SetMaxOpenConns(1)

	if err := DB.Ping(); err != nil {
		log.Fatal("Нет соединения с БД:", err)
	}

	RunMigrations()
	log.Println("✅ База данных готова")
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}
