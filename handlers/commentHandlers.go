package handlers

import (
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	commentText := r.FormValue("commentText")
	postID := r.FormValue("postID")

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
	http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentLikeDislikeHandler(w http.ResponseWriter, r *http.Request, actionType string) {
	postID := r.FormValue("postID")
	commentID := r.FormValue("commentID")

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

	http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentLikeHandler(w http.ResponseWriter, r *http.Request) {
	CommentLikeDislikeHandler(w, r, "commentLike")
}

func CommentDislikeHandler(w http.ResponseWriter, r *http.Request) {
	CommentLikeDislikeHandler(w, r, "commentDislike")
}
