package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	var LoggedInUserID int

	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		LoggedInUserID = 0
		// LoggedInUsername = ""
		http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {

		LoggedInUserID = session.UserID
		// LoggedInUsername = user.Username
	}

	fmt.Println("here1")
	data := struct {
		Message    string   `json:"message"`
		Catigories []string `json:"catigories"`
	}{}
	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, 400)
		return
	}

	message := data.Message
	categories := data.Catigories
	fmt.Println(message)
	fmt.Println(categories)
	validCategories := map[string]bool{
		"":        true,
		"General": true,
		"Sport":   true,
		"Gaming":  true,
	}
	val := len(strings.TrimSpace(message)) == 0
	if val {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if message == "" {
		// ErrorPage(w, http.StatusBadRequest)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	fmt.Println(len(categories))
	if len(categories) == 1 {
		if categories[0] == "" {

			fmt.Println("'cats'")
			categories[0] = "General"
		}
	}
	for _, category := range categories {
		if !validCategories[category] {
			// ErrorPage(w, http.StatusBadRequest)
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
	}

	post := dbConn.Post{
		PostText: message,
		UserID:   LoggedInUserID,
	}
	dbConn.CreatePost(post, categories)
	// http.Redirect(w, r, "/home", http.StatusFound)
}

func PostLikeDislikeHandler(w http.ResponseWriter, r *http.Request, actionType string) {
	var LoggedInUserID int

	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		LoggedInUserID = 0
		// LoggedInUsername = ""
		http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {

		LoggedInUserID = session.UserID
		// LoggedInUsername = user.Username
	}
	data := struct {
		PostID string `json:"postID"`
	}{}

	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, 400)
		return
	}

	fmt.Println(data)

	postID := data.PostID

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error="+actionType, http.StatusFound)
		return
	}

	switch actionType {
	case "postLike":
		err = dbConn.AddPostLike(LoggedInUserID, postIDInt)
		if err != nil {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
	case "postDislike":
		err = dbConn.AddPostDislike(LoggedInUserID, postIDInt)
		if err != nil {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
	default:
		log.Printf("invalid post action type: %s", actionType)
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)

}

func PostLikeHandler(w http.ResponseWriter, r *http.Request) {
	PostLikeDislikeHandler(w, r, "postLike")
}

func PostDislikeHandler(w http.ResponseWriter, r *http.Request) {
	PostLikeDislikeHandler(w, r, "postDislike")
}
