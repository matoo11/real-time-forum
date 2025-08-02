package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Response struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type ChatData struct {
	Message          string    `json:"message"`
	RecieverID       int       `json:"recieverID"`
	SenderID         int       `json:"senderID"`
	SenderUsername   string    `json:"senderUsername"`
	RecieverUsername string    `json:"recieverUsername"`
	Time             time.Time `json:"time"`
}

type SafeConn struct {
	Conn *websocket.Conn
	Mu   sync.Mutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients sync.Map

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {

	var LoggedInUserID int
	var LoggedInUsername string
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	} else {
		LoggedInUserID = session.UserID
		_, err := dbConn.GetUserByID(LoggedInUserID)
		if err != nil {
			fmt.Println("super fuck error")
			return
		}

	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade: %v", err)
		return
	}
	defer func() {
		if sconn := GetClientConn(LoggedInUserID); sconn != nil {
			sconn.Mu.Lock()
			sconn.Conn.Close()
			sconn.Mu.Unlock()
		}
	}()

	check := GetClientConn(LoggedInUserID)
	if check != nil {
		check.Mu.Lock()
		check.Conn.WriteJSON(Response{
			Type: "forceDisconnect",
			Data: "Another session has been opened. This one will be closed.",
		})
		check.Conn.Close()
		time.Sleep(100 * time.Millisecond)
		check.Mu.Unlock()
	}
	// fmt.Println(conn)
	clients.Store(LoggedInUserID, &SafeConn{Conn: conn})
	log.Println("Client connected")
	count := 0
	clients.Range(func(_, _ any) bool {
		count++
		return true
	})
	fmt.Println("connected clients: ", count)

	updateOnlineUsers()
	for {
		var msg Response
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}

		session, err := dbConn.GetSessionFromCookie(r)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			break
		} else {
			LoggedInUserID = session.UserID
			User, err := dbConn.GetUserByID(LoggedInUserID)
			if err != nil {
				fmt.Println("super fuck error")
				break
			}
			LoggedInUsername = User.Username

		}
		switch msg.Type {
		case "chat":
			if dataMap, ok := msg.Data.(map[string]interface{}); ok {

				message, ok1 := dataMap["message"].(string)
				sentom, ok2 := dataMap["sento"].(string)
				fmt.Println("sento: " + sentom)
				if ok1 && ok2 {
					sento, err := strconv.Atoi(sentom)
					if err != nil {
						fmt.Println("sendchat error")
						break
					}
					if len(message) >= 100 {
						chat := ChatData{
							Message: "The message is too long",
						}
						response := Response{
							Type: "chat",
							Data: chat,
						}
						if sconn := GetClientConn(LoggedInUserID); sconn != nil {
							sconn.Mu.Lock()
							sconn.Conn.WriteJSON(response)
							sconn.Mu.Unlock()
						}

					} else if len(strings.TrimSpace(message)) == 0 || len(message) == 0 {
						chat := ChatData{
							Message: "Enter a valid message",
						}
						response := Response{
							Type: "chat",
							Data: chat,
						}
						if sconn := GetClientConn(LoggedInUserID); sconn != nil {
							sconn.Mu.Lock()
							sconn.Conn.WriteJSON(response)
							sconn.Mu.Unlock()
						}

					} else {
						sendChatMessage(LoggedInUserID, LoggedInUsername, sento, message)

					}
				} else {
					log.Println("Invalid type in WebSocket message")
				}
			}
		case "typing":

			if dataMap, ok := msg.Data.(map[string]interface{}); ok {

				sentom, ok2 := dataMap["sento"].(string)
				fmt.Println("sento: " + sentom)
				if ok2 {
					sento, err := strconv.Atoi(sentom)
					if err != nil {
						fmt.Println("sendchat error")
						break
					}

					sendTypingNotification(LoggedInUserID, LoggedInUsername, sento)
				} else {
					log.Println("Invalid type in WebSocket message")
				}
			}
		}

		log.Printf("Received: %+v", msg.Data)

	}

	log.Println("Client disconnected")
	conn.Close()
	clients.Delete(LoggedInUserID)
	updateOnlineUsers()

}

// TODO write a func retrieve the messages from the database
// then load it into the chat
func sendTypingNotification(owner int, ownerUsername string, sento int) {
	sentoConn := GetClientConn(sento)
	if sentoConn == nil {
		fmt.Println("the user is not online")
		conn := GetClientConn(owner)
		if conn == nil {
			fmt.Println("fuck error")
			return
		}

		chat := ChatData{
			Message: "user is not online",
		}
		response := Response{
			Type: "chat",
			Data: chat,
		}
		conn.Mu.Lock()
		conn.Conn.WriteJSON(response)
		conn.Mu.Unlock()
		return
	}
	chat := ChatData{
		RecieverID:     sento,
		SenderID:       owner,
		SenderUsername: ownerUsername,
	}

	response := Response{
		Type: "typing",
		Data: chat,
	}
	sentoConn.Mu.Lock()
	sentoConn.Conn.WriteJSON(response)
	sentoConn.Mu.Unlock()

}
func sendChatMessage(owner int, ownerUsername string, sento int, message string) {

	sentoConn := GetClientConn(sento)
	if sentoConn == nil {
		fmt.Println("the user is not online")
		conn := GetClientConn(owner)
		if conn == nil {
			fmt.Println("fuck error")
			return
		}

		chat := ChatData{
			Message: "user is not online",
		}
		response := Response{
			Type: "chat",
			Data: chat,
		}
		conn.Mu.Lock()
		conn.Conn.WriteJSON(response)
		conn.Mu.Unlock()

		return
	}
	chat := ChatData{
		Message:        message,
		RecieverID:     sento,
		SenderID:       owner,
		SenderUsername: ownerUsername,
	}
	dbchat := dbConn.Chat{
		SenderID:    chat.SenderID,
		ReceiverID:  chat.RecieverID,
		MessageText: chat.Message,
		CreatedByID: chat.SenderID,
	}
	dbConn.CreateChatMessage(dbchat)
	response := Response{
		Type: "chat",
		Data: chat,
	}
	sentoConn.Mu.Lock()
	sentoConn.Conn.WriteJSON(response)
	sentoConn.Mu.Unlock()

}

func updateOnlineUsers() {
	var onlineUsers []int
	clients.Range(func(key, value interface{}) bool {

		onlineUsers = append(onlineUsers, key.(int))

		return true
	})
	response := Response{
		Type: "onlineUsers",
		Data: onlineUsers,
	}
	BroadCast(response)

}

func BroadCast(response interface{}) {
	clients.Range(func(key, value interface{}) bool {
		sconn, ok := value.(*SafeConn)
		if ok {
			sconn.Mu.Lock()
			sconn.Conn.WriteJSON(response)
			sconn.Mu.Unlock()
		}
		return true
	})
}

func GetClientConn(id int) *SafeConn {
	value, ok := clients.Load(id)
	if !ok {
		return nil
	}
	sconn, ok := value.(*SafeConn)
	if !ok {
		return nil
	}
	return sconn
}
