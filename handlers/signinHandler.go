package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func SigninHandler(w http.ResponseWriter, r *http.Request, data Login) {
	if r.Method == http.MethodGet {
		UnauthorizedAccessHandler(w, r)
		return
	}

	if r.Method == http.MethodPost {
		username := data.Username
		password := data.Password
		username = strings.TrimSpace(username)

		if username == "" || password == "" {
			feedBack := "username or password cannot be empty"
			RenderSigninFeedback(w, feedBack)
			return
		}

		user, err := dbConn.VerifyUserPassword(username, password)
		if err != nil {
			feedBack := "wrong username or password"
			fmt.Println((feedBack))
			w.WriteHeader(http.StatusBadRequest)
			RenderSigninFeedback(w, feedBack)
			return
		}

		SessionHandler(w, r, user.UserID)

	} else {
		ErrorPage(w, http.StatusMethodNotAllowed)
	}
}

func UnauthorizedAccessHandler(w http.ResponseWriter, r *http.Request) {
	errorMessage := r.URL.Query().Get("error")
	var errorText string

	switch errorMessage {
	case "postLike":
		errorText = "You need to sign in to like a post. Please log in and try again."

	case "postDislike":
		errorText = "You need to sign in to dislike a post. Please log in and try again."

	case "commentLike":
		errorText = "You need to sign in to like a comment. Please log in and try again."

	case "commentDislike":
		errorText = "You need to sign in to dislike a comment. Please log in and try again."

	case "createPost":
		errorText = "You need to sign in to create a post. Please log in and try again."

	case "createComment":
		errorText = "You need to sign in to add a comment. Please log in and try again."

	default:
		errorText = ""
	}

	RenderSigninFeedback(w, errorText)
}

func RenderSigninFeedback(w http.ResponseWriter, feedback string) {
	signUpFeedback := struct {
		Feedback string
	}{
		Feedback: feedback,
	}
	// RenderTemplate(w, templates["signin"], signUpFeedback)
	jsonEncode(w, signUpFeedback)
}
