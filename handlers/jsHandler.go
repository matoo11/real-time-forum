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

	jsonDecode(w, r, &data)
	SigninHandler(w, r, data)

}

func signUpHandlerJs(w http.ResponseWriter, r *http.Request) {
	var data SignupRequest
	jsonDecode(w, r, &data)
	SignupHandler(w, r, data)
}

func jsonDecode(w http.ResponseWriter, r *http.Request, data interface{}) {
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		fmt.Println("here")
		fmt.Println(err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	fmt.Println("json")
}

func jsonEncode(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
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
		jsonEncode(w, response)
	} else {
		jsonEncode(w, response)
	}
}

// func categoriesHandler(w http.ResponseWriter, r *http.Request) {

// }
