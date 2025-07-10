package handlers

import (
	"encoding/json"
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

type Test struct {
	Text string `json:"text"`
}

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func jsHandler(w http.ResponseWriter) {
	data := Test{
		Text: "testing",
	}

	w.Header().Set("Content-Type", "application/json")
	jsonEncode(w, data)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var data Login

	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, 400)
		return
	}
	SigninHandler(w, r, data)

}

func signUpHandlerJs(w http.ResponseWriter, r *http.Request) {
	var data SignupRequest
	if err := jsonDecode(w, r, &data); err != nil {
		ErrorPage(w, 400)
		return
	}
	SignupHandler(w, r, data)
}

func jsonDecode(w http.ResponseWriter, r *http.Request, data interface{}) error {
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		fmt.Println("here")
		fmt.Println(err)
		
		return err
	}
	
	return nil
}

func jsonEncode(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		// http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return err
	}
	return nil
}

func cookieAuth(w http.ResponseWriter, r *http.Request) {
	_, err := dbConn.GetSessionFromCookie(r)
	response := struct {
		Cookie bool `json:"cookie"`
	}{
		Cookie: true,
	}
	if err != nil {
		response.Cookie = false
		if err := jsonEncode(w, response); err != nil {
			http.Error(w,http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		}
	} else {
		if err := jsonEncode(w, response); err != nil {
			http.Error(w,http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		}
	}
}

// func categoriesHandler(w http.ResponseWriter, r *http.Request) {

// }
