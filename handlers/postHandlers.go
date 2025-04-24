package handlers

import (
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	message := r.FormValue("post")
	categories := r.Form["category"]
	validCategories := map[string]bool{
		"":        true,
		"General": true,
		"Sport":   true,
		"Gaming":  true,
	}

	if message == "" {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	for _, category := range categories {
		if !validCategories[category] {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
	}

	post := dbConn.Post{
		PostText: message,
		UserID:   LoggedInUserID,
	}
	dbConn.CreatePost(post, categories)
	http.Redirect(w, r, "/home", http.StatusFound)
}

func PostLikeDislikeHandler(w http.ResponseWriter, r *http.Request, actionType string) {

	postID := r.FormValue("postID")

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

	http.Redirect(w, r, "/home", http.StatusFound)

}

func PostLikeHandler(w http.ResponseWriter, r *http.Request) {
	PostLikeDislikeHandler(w, r, "postLike")
}

func PostDislikeHandler(w http.ResponseWriter, r *http.Request) {
	PostLikeDislikeHandler(w, r, "postDislike")
}
