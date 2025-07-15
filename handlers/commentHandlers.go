package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	// commentText := r.FormValue("commentText")
	// postID := r.FormValue("postID")

	// var LoggedInUsername string
	var LoggedInUserID int

	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		LoggedInUserID = 0
		// LoggedInUsername = ""
		// http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {

		LoggedInUserID = session.UserID
		// LoggedInUsername = user.Username
	}

	data := struct {
		CommentText string `json:"commentText"`
		PostID      string `json:"postID"`
	}{}

	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}
	fmt.Println("comments here")
	commentText := data.CommentText
	postID := data.PostID
	val := len(strings.TrimSpace(commentText)) == 0
	if val {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if commentText == "" {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=createComment", http.StatusFound)
		return
	}

	newComment := dbConn.Comment{
		CommentText:     commentText,
		PostID:          postIDInt,
		CreatedByID:     LoggedInUserID,
		LastUpdatedByID: LoggedInUserID,
	}

	err = dbConn.CreateComment(newComment)
	if err != nil {
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	// http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentLikeDislikeHandler(w http.ResponseWriter, r *http.Request, actionType string) {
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

	// postID := r.FormValue("postID")
	// commentID := r.FormValue("commentID")
	data := struct {
		PostID    string `json:"postID"`
		CommentID string `json:"commentID"`
	}{}

	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, 400)
		return
	}
	postID := data.PostID
	commentID := data.CommentID

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error="+actionType, http.StatusFound)
		return
	}

	switch actionType {
	case "commentLike":
		err = dbConn.AddCommentLike(LoggedInUserID, postIDInt, commentIDInt)
		if err != nil {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
	case "commentDislike":
		err = dbConn.AddCommentDislike(LoggedInUserID, postIDInt, commentIDInt)
		if err != nil {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
	default:
		log.Printf("invalid comment action type: %s", actionType)
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	// http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentLikeHandler(w http.ResponseWriter, r *http.Request) {
	CommentLikeDislikeHandler(w, r, "commentLike")
}

func CommentDislikeHandler(w http.ResponseWriter, r *http.Request) {
	CommentLikeDislikeHandler(w, r, "commentDislike")
}
