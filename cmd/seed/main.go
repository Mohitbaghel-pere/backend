package main

import (
	"license-management-backend/internal/auth"
	"license-management-backend/internal/database"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := "./license_management.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}

	db, err := database.Initialize(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Check if admin already exists
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check admin: %v", err)
	}

	if count > 0 {
		log.Println("Admin user already exists")
		return
	}

	// Create admin user
	email := "admin@example.com"
	password := "admin123"
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	query := `INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'admin')`
	_, err = db.Exec(query, email, passwordHash)
	if err != nil {
		log.Fatalf("Failed to create admin: %v", err)
	}

	log.Printf("Admin user created successfully!")
	log.Printf("Email: %s", email)
	log.Printf("Password: %s", password)
}

