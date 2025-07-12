package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"time"
)

type SignupRequest struct {
	Username        string     `json:"username"`
	Email           string     `json:"email"`
	Password        string     `json:"password"`
	ConfirmPassword string     `json:"confirmPassword"`
	FirstName       string     `json:"firstName"`
	LastName        string     `json:"lastName"`
	DateOfBirth     *time.Time `json:"dateOfBirth"`
}

// ============================================================
//                   Main Functions
// ============================================================

// SignupHandler - Handles user sign-up by verifying the user's details,
// creating a new user, and storing the user's information.
func SignupHandler(w http.ResponseWriter, r *http.Request, data SignupRequest) {
	if r.Method == http.MethodGet {
		return
	}

	if r.Method == http.MethodPost {
		
		requestBody := data
		err := VerifyUserInfo(requestBody)
		if err != nil {
			feedback := err.Error()
			w.WriteHeader(http.StatusBadRequest)
			// fmt.Println(feedback)
			RenderSignupFeedback(w, feedback, "error")
			return
		}

		userInfo := GenerateNewValidUser(requestBody)

		if err = dbConn.CreateUser(userInfo); err != nil {
			fmt.Println("here?")
			http.Error(w, http.StatusText(500), 500)
			// ErrorPage(w, http.StatusInternalServerError)
			return
		}

		fmt.Println("fuck sign up")
		feedback := "Registration successful!"
		RenderSignupFeedback(w, feedback, "success")
		updateOnlineUsers()
	} else {
		fmt.Println("here2")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		// ErrorPage(w, http.StatusMethodNotAllowed)
	}
}

// ============================================================
//                   Helper Functions
// ============================================================

// GenerateNewValidUser - Returns a User Struct from the SignupRequest
func GenerateNewValidUser(requestInfo SignupRequest) dbConn.User {
	user := dbConn.User{
		Username:    requestInfo.Username,
		Password:    requestInfo.Password,
		Email:       requestInfo.Email,
		FirstName:   requestInfo.FirstName,
		LastName:    requestInfo.LastName,
		DateOfBirth: requestInfo.DateOfBirth,
	}
	return user
}

// ParseSignupRequest - Extracts the sign-up request data from the "Front End"
func ParseSignupRequest(r *http.Request) (SignupRequest, error) {
	var requestBody SignupRequest

	err := r.ParseForm()
	if err != nil {
		return requestBody, err
	}

	requestBody.Username = r.FormValue("username")
	requestBody.Email = r.FormValue("email")
	requestBody.Password = r.FormValue("password")
	requestBody.ConfirmPassword = r.FormValue("confirmPassword")
	requestBody.FirstName = r.FormValue("firstName")
	requestBody.LastName = r.FormValue("lastName")

	dateStr := r.FormValue("dateOfBirth")
	requestBody.DateOfBirth, err = ConvertStringToDate(dateStr)
	if err != nil {
		return requestBody, err
	}

	return requestBody, nil
}

func ConvertStringToDate(dateStr string) (*time.Time, error) {
	if dateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return &time.Time{}, fmt.Errorf("invalid date format, expected YYYY-MM-DD: %s", dateStr)
		}
		return &parsedDate, nil
	}
	return nil, nil
}

// ! // HACK: Maybe we need to shift this function to a seperate file called "render.go"
// RenderSignupFeedback - Renders the Feedback to the signup template
func RenderSignupFeedback(w http.ResponseWriter, feedback string, feedbackType string) {
	signUpFeedback := struct {
		Feedback     string `json:"Feedback"`
		FeedbackType string `json:"FeedbackType"`
	}{
		Feedback:     feedback,
		FeedbackType: feedbackType,
	}

	jsonEncode(w, signUpFeedback)
	fmt.Println(feedback, feedbackType)
}
