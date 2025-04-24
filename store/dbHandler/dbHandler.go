package dbHandler

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

func OpenDB() error {
	dbFile := "forum.db"
	dbFilePath := "./store/dbHandler/forum.db"
	sqlCommandsFilePath := "./store/dbHandler/db.sql"
	var err error
	var recreatedFlag bool

	// Check if the database file exists and recreate it if it doesn't
	if FileExists(dbFilePath) {
		log.Printf("Database file %s already exists. Skipping recreation.\n", dbFile)
	} else {
		err := ReCreateDB(sqlCommandsFilePath, dbFilePath)
		if err != nil {
			return err
		}
		recreatedFlag = true
	}

	DB, err = sql.Open("sqlite3", dbFilePath)
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}

	if recreatedFlag {
		err = CreateAdminUser()
		if err != nil {
			log.Print(err)
			// log.Println("Creation of Admin user failed")
		}
	}

	return nil
}

func ReCreateDB(sqlCommandsFilePath, dbFilePath string) error {
	sqlCommands, err := os.ReadFile(sqlCommandsFilePath)
	if err != nil {
		return fmt.Errorf("failed to read SQL file: %v", err)
	}

	DB, err := sql.Open("sqlite3", dbFilePath)
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}
	defer DB.Close()

	// Split SQL commands and Convert it to string
	commands := strings.Split(string(sqlCommands), ";")

	// Execute each SQL command
	for _, command := range commands {
		trimmedCommand := strings.TrimSpace(command)
		if trimmedCommand == "" {
			continue
		}
		if _, err := DB.Exec(trimmedCommand); err != nil {
			return fmt.Errorf("failed to execute SQL command: %s, error: %v", trimmedCommand, err)
		}
	}

	log.Println("Database has been successfully re-created")
	return nil
}

// FileExists - Checks wether a file exits or not and makes sure that it is not a directory which has the same name
func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir()
}

func CreateAdminUser() error {
	dob := time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC)

	user := struct {
		Username, Password, Email string
		FirstName, LastName       string
		DateOfBirth               *time.Time
		UserRoleID                int
		CreatedByID               int
		CreationTime              time.Time
		LastUpdatedByID           int
		LastUpdatedTime           time.Time
		IsActive                  bool
	}{
		Username:    "admin",
		Password:    "q1w2e3r4",
		Email:       "Admin@Reboot01.com",
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: &dob,
		UserRoleID:  1,
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}

	statement := `INSERT INTO Users 
        (User_Name, 
		Password, 
		Email, 
		First_Name, 
		Last_Name, 
		Date_Of_Birth, 
		Created_By_ID, 
		Creation_Time, 
		Last_Updated_By_ID, 
		Last_Updated_Time)
        VALUES (?,?,?,?,?,?,?,?,?,?)`

	currentTime := time.Now().Format("2006-01-02 15:04:05")

	_, err = DB.Exec(statement, user.Username, hashedPassword, user.Email, user.FirstName, user.LastName, user.DateOfBirth, user.UserRoleID, currentTime, 1, currentTime)
	if err != nil {
		return fmt.Errorf("failed to create user: %v", err)
	}

	return nil
}
