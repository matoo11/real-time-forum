package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	UserID                    int
	Username, Password, Email string
	FirstName, LastName       string
	DateOfBirth               *time.Time
	UserRoleID                int
	CreatedByID               int
	CreationTime              time.Time
	LastUpdatedByID           int
	LastUpdatedTime           time.Time
	IsActive                  bool
}

//! // FIXME: Add Is_Active condition in all statements

func CreateUser(user User) error {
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

	_, err = dbHandler.DB.Exec(statement, user.Username, hashedPassword, user.Email, user.FirstName, user.LastName, user.DateOfBirth, 1, currentTime, 1, currentTime)
	if err != nil {
		return fmt.Errorf("failed to create user: %v", err)
	}

	return nil
}

func GetAllUsers() ([]DisplayedUsers, error) {
	var users []DisplayedUsers
	statement := `SELECT User_id, User_Name,
	First_Name, Last_Name FROM Users`
	data, err := dbHandler.DB.Query(statement)
	if err != nil {
		fmt.Println("fuck2")
		return nil, err
	}
	defer data.Close()
	for data.Next() {
		var user DisplayedUsers
		err := data.Scan(&user.UserID,
			&user.Username,
			&user.FirstName,
			&user.LastName)
		if err != nil {
			fmt.Println("fuck4")
			return nil, err
		}
		users = append(users, user)
	}
	if err := data.Err(); err != nil {
		fmt.Println("fuck3")
		return nil, err
	}
	return users, nil
}	

func GetUserByID(userID int) (User, error) {
	statement := "SELECT * FROM Users WHERE User_ID = ? AND Is_Active = 1"
	var user User
	err := dbHandler.DB.QueryRow(statement, userID).Scan(&user.UserID, &user.Username, &user.Password, &user.Email, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.UserRoleID, &user.CreatedByID, &user.CreationTime, &user.LastUpdatedByID, &user.LastUpdatedTime, &user.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return User{}, fmt.Errorf("user does not exist: %v", err)
		}
		return User{}, fmt.Errorf("failed to query user: %v", err)
	}

	return user, nil
}

func UpdateUser(userID int) error {
	user, err := GetUserByID(userID) // temp
	if err != nil {
		return fmt.Errorf("failed to get the user: %v", err)
	}
	//! // FIXME: retrieve all user data from the front end

	statement := `UPDATE Users SET
	User_Name = ?,
	Email = ?,
	First_Name = ?,
	Last_Name = ?,
	Date_Of_Birth = ?
	WHERE User_ID = ?`
	_, err = dbHandler.DB.Exec(statement, user.Username, user.Email, user.FirstName, user.LastName, user.DateOfBirth, userID)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func DeleteUser(userID int) {
	statement := `DELETE FROM Users WHERE User_ID = ?`
	_, err := dbHandler.DB.Exec(statement, userID)
	if err != nil {
		log.Fatal(err)
	}
}

func CreateAdminUser() error {
	user := User{
		Username:        "admin",
		Password:        "q1w2e3r4",
		Email:           "Admin@Reboot01.com",
		FirstName:       "John",
		LastName:        "Doe",
		UserRoleID:      1,
		CreatedByID:     1,
		CreationTime:    time.Now(),
		LastUpdatedByID: 1,
		LastUpdatedTime: time.Now(),
		IsActive:        true,
	}

	if err := CreateUser(user); err != nil {
		return err
	}
	return nil
}
