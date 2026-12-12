package main

import (
	"fmt"
	"log"

	"inventory/config"
)

func main() {

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal("Config error:", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer db.Close()

	fmt.Println("PostgreSQL Connected Successfully!")

}
