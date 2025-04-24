package dbConn

import (
	"fmt"
	"forum/store/dbHandler"
	"log"
)

func SignIn(usernameInput, passwordInput string) error {
	var statement string
	statement = "SELECT User_ID FROM Users WHERE User_Name = ? AND Is_Active = 1"

	var userID int
	err := dbHandler.DB.QueryRow(statement, usernameInput).Scan(&userID)
	if err != nil {
		return fmt.Errorf("error querying user id")
	}

	if userID == 0 {
		return fmt.Errorf("username does not exist")
	}

	statement = "SELECT User_ID FROM Sessions WHERE User_ID = ? AND Is_Active = 1"
	rows, err := dbHandler.DB.Query(statement, usernameInput)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		err := rows.Scan(&userID)
		if err != nil {
			log.Fatal(err)
		}
	}

	user, err := GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get the user: %v", err)
	}
	if passwordInput != user.Password {
		return fmt.Errorf("password is incorrect")
	}

	CreateSession(userID)

	return nil
}
