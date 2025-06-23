package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

// TODO create a handler that link between the websocket chat messages and the database
// param (message, senderID, recieverID)
func LoadMessagesFromDatabase(w http.ResponseWriter, r *http.Request) {
	var LoggedInUserID int

	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {

		http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {
		LoggedInUserID = session.UserID

	}
	type recieverID struct {
		ToID string `json:"toID"`
	}
	var toID recieverID
	jsonDecode(w, r, &toID)
	ToID, err := strconv.Atoi(toID.ToID)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	messages, err := dbConn.GetChatMessagesBetweenUsers(LoggedInUserID, ToID)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	data := []ChatData{}
	for _, message := range messages {
		sender, err := dbConn.GetUserByID(message.SenderID)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		reciever, err := dbConn.GetUserByID(message.ReceiverID)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		data = append(data, ChatData{
			Message:          message.MessageText,
			RecieverID:       message.ReceiverID,
			SenderID:         message.SenderID,
			SenderUsername:   sender.Username,
			RecieverUsername: reciever.Username,
		})
	}
	jsonEncode(w, data)
}
