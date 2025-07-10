package handlers

import (
	"fmt"
	"html/template"
	"net/http"
)

var loadError error


func MainHandler(w http.ResponseWriter, r *http.Request) {
	if loadError != nil {
		http.Error(w,http.StatusText(500), 500)
		return
	}
	switch r.URL.Path {
	case "/":
		RenderTemplate(w, "./web/templates/main.html", nil)
	case "/auth":
		cookieAuth(w, r)
	case "/test":
		fmt.Println("test")
		jsHandler(w)
	case "/login":
		// fmt.Println("routes")
		loginHandler(w, r)
	case "/signup":
		signUpHandlerJs(w, r)
	case "/catigories":

	case "/post":
		HomeHandler(w, r)
	case "/api/createPost":
		fmt.Println("worked")
		CreatePostHandler(w, r)
	case "/api/createComment":
		CreateCommentHandler(w, r)
	case "/api/post_like":
		PostLikeHandler(w, r)
	case "/api/post_dislike":
		PostDislikeHandler(w, r)
	case "/api/comment_like":
		CommentLikeHandler(w, r)
	case "/api/comment_dislike":
		CommentDislikeHandler(w, r)
	case "/api/ws":
		WebsocketHandler(w, r)
	case "/api/chatMessages":
		LoadMessagesFromDatabase(w, r)
	case "/signout":
		SignoutHandler(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		RenderTemplate(w, "./web/templates/main.html", nil)
		// ErrorPage(w, http.StatusNotFound)
	}
}

func ErrorPage(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

func RenderTemplate(w http.ResponseWriter, path string, data interface{}) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w,http.StatusText(500), 500)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w,http.StatusText(500), 500)
	}
}
