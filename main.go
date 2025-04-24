package main

import (
	"forum/server"
	"forum/store/dbHandler"
	"log"
)

func init() {
	err := dbHandler.OpenDB()
	if err != nil {
		log.Fatalf("failed to open DB: %v\n", err)
	}
	log.Println("Database connection established successfully.")
}

func main() {
	defer dbHandler.DB.Close()
	server.StartServer()
}
