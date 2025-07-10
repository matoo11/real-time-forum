package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"

	"golang.org/x/crypto/bcrypt"
)

func VerifyUserPassword(username, password string) (*User, error) {
	var user User
	err := dbHandler.DB.QueryRow("SELECT User_ID, User_Name, Password, Email, First_Name, Last_Name, User_Role_ID, Is_Active FROM Users WHERE User_Name = ?", username).
		Scan(&user.UserID, &user.Username, &user.Password, &user.Email, &user.FirstName, &user.LastName, &user.UserRoleID, &user.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			// return nil, fmt.Errorf("invalid username or password")
			errr := dbHandler.DB.QueryRow("SELECT User_ID, User_Name, Password, Email, First_Name, Last_Name, User_Role_ID, Is_Active FROM Users WHERE Email = ?", username).
				Scan(&user.UserID, &user.Username, &user.Password, &user.Email, &user.FirstName, &user.LastName, &user.UserRoleID, &user.IsActive)
			if errr != nil {
				if err == sql.ErrNoRows {
					return nil, fmt.Errorf("invalid username or password")
				}
				return nil, fmt.Errorf("error querying database: %v", err)
			}
		} else {
			return nil, fmt.Errorf("error querying database: %v", err)
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	return &user, nil
}
