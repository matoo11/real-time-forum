package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	var LoggedInUsername string
	var LoggedInUserID int
	
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		LoggedInUserID = 0
		LoggedInUsername = ""
		http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {
		user, err := dbConn.GetUserByID(session.UserID)
		if err != nil {
			fmt.Println(err)
		}
		LoggedInUserID = session.UserID
		LoggedInUsername = user.Username
	}
	if r.Method == http.MethodGet {
		var displayedPosts []dbConn.DisplayedPost
		var err error
		category := r.URL.Query().Get("category")
		if category != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByCategory(category, LoggedInUserID)
			if err != nil {
				fmt.Println(err)
				ErrorPage(w, http.StatusNotFound)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			// RenderTemplate(w, "./web/templates/home.html", data)
			if err := jsonEncode(w, data); err != nil {
				ErrorPage(w, 500)
				return
			}
			return
		}

		myPosts := r.URL.Query().Get("myposts")
		if myPosts != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByUserID(LoggedInUserID)
			if err != nil {
				fmt.Println(err)
				ErrorPage(w, http.StatusNotFound)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			// RenderTemplate(w, "./web/templates/home.html", data)
			if err := jsonEncode(w, data); err != nil {
				ErrorPage(w, 500)
				return
			}
			return
		}
		myLikedPosts := r.URL.Query().Get("mylikedposts")
		if myLikedPosts != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByLikedPost(LoggedInUserID)
			if err != nil {
				fmt.Println(err)
				ErrorPage(w, http.StatusNotFound)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			// RenderTemplate(w, "./web/templates/home.html", data)
			if err := jsonEncode(w, data); err != nil {
				ErrorPage(w, 500)
				return
			}
			return
		}
		displayedPosts, err = dbConn.RetrieveAllDataForDisplay(LoggedInUserID)
		if err != nil {
			fmt.Println(err)
			ErrorPage(w, http.StatusNotFound)
			return
		}
		displayedUsers, err := dbConn.GetAllUsers()
		if err != nil {
			fmt.Println("fuck")
			return
		}
		data := dbConn.Data{
			UserID: LoggedInUserID,
			Username:       LoggedInUsername,
			DisplayedPosts: displayedPosts,
			DisplayedUsers: displayedUsers,
		}
		fmt.Println("home")

		if err := jsonEncode(w, data); err != nil {
			ErrorPage(w, 500)
			return
		}
		return
	}

	if r.Method == http.MethodPost {
		CreatePostHandler(w, r)
		return
	}

	ErrorPage(w, http.StatusMethodNotAllowed)
}
