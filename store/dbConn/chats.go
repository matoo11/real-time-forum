package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"
	"time"
)

type Chat struct {
	ChatID       int
	SenderID     int
	ReceiverID   int
	MessageText  string
	SentTime     time.Time
	IsRead       bool
	CreatedByID  int
	CreationTime time.Time
	IsOnline     bool
}

func CreateChatMessage(chat Chat) error {
	statement := `INSERT INTO Chats
    (
        SenderID,
        ReceiverID,
        MessageText,
        Sent_Time,
        Is_Read,
        Created_By_ID,
        Creation_Time,
        IsOnline
    )
    VALUES
    (?, ?, ?, ?, ?, ?, ?, ?)`
	chat.SentTime = time.Now()
	formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")
	formattedSentTime := chat.SentTime.Format("2006-01-02 15:04:05")

	_, err := dbHandler.DB.Exec(
		statement,
		chat.SenderID,
		chat.ReceiverID,
		chat.MessageText,
		formattedSentTime,
		chat.IsRead,
		chat.CreatedByID,
		formattedCurrentTime,
		chat.IsOnline,
	)
	if err != nil {
		return fmt.Errorf("failed to create chat message: %v", err)
	}

	return nil
}

func GetChatMessagesBetweenUsers(user1ID, user2ID int) ([]Chat, error) {
	statement := `SELECT
        ChatID,
        SenderID,
        ReceiverID,
        MessageText,
        Sent_Time,
        Is_Read,
        Created_By_ID,
        Creation_Time,
        IsOnline
    FROM Chats
    WHERE ((SenderID = ? AND ReceiverID = ?) OR
           (SenderID = ? AND ReceiverID = ?))
    ORDER BY Sent_Time ASC`

	rows, err := dbHandler.DB.Query(statement, user1ID, user2ID, user2ID, user1ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat messages: %v", err)
	}
	defer rows.Close()

	var chats []Chat
	for rows.Next() {
		var chat Chat
		var sentTimeStr string
		var creationTimeStr string

		err := rows.Scan(
			&chat.ChatID,
			&chat.SenderID,
			&chat.ReceiverID,
			&chat.MessageText,
			&sentTimeStr,
			&chat.IsRead,
			&chat.CreatedByID,
			&creationTimeStr,
			&chat.IsOnline,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chat message: %v", err)
		}

		chat.SentTime, _ = time.Parse("2006-01-02 15:04:05", sentTimeStr)
		chat.CreationTime, _ = time.Parse("2006-01-02 15:04:05", creationTimeStr)

		chats = append(chats, chat)
	}

	return chats, nil
}

func MarkMessagesAsRead(receiverID, senderID int) error {
	statement := `UPDATE Chats
    SET Is_Read = 1
    WHERE ReceiverID = ? AND SenderID = ? AND Is_Read = 0`

	_, err := dbHandler.DB.Exec(statement, receiverID, senderID)
	if err != nil {
		return fmt.Errorf("failed to mark messages as read: %v", err)
	}

	return nil
}

func GetUnreadMessageCount(userID int) (int, error) {
	statement := `SELECT COUNT(*) FROM Chats
    WHERE ReceiverID = ? AND Is_Read = 0`

	var count int
	err := dbHandler.DB.QueryRow(statement, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get unread message count: %v", err)
	}

	return count, nil
}

func GetRecentChats(userID int) ([]int, error) {
	statement := `SELECT DISTINCT
        CASE
            WHEN SenderID = ? THEN ReceiverID
            ELSE SenderID
        END as other_user
    FROM Chats
    WHERE (SenderID = ? OR ReceiverID = ?)
    ORDER BY Sent_Time DESC
    LIMIT 20`

	rows, err := dbHandler.DB.Query(statement, userID, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent chats: %v", err)
	}
	defer rows.Close()

	var userIDs []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user ID: %v", err)
		}
		userIDs = append(userIDs, id)
	}

	return userIDs, nil
}

// func MarkAllMessagesAsRead(receiverID int) error {
//     statement := `UPDATE Chats SET Is_Read = 1 WHERE ReceiverID = ? AND Is_Read = 0`
//     _, err := dbHandler.DB.Exec(statement, receiverID)
//     if err != nil {
//         return fmt.Errorf("failed to mark all messages as read: %v", err)
//     }
//     return nil
// }

func UpdateOnlineStatus(userID int, isOnline bool) error {
	statement := `UPDATE Chats
    SET IsOnline = ?
    WHERE SenderID = ? OR ReceiverID = ?`

	_, err := dbHandler.DB.Exec(statement, isOnline, userID, userID)
	if err != nil {
		return fmt.Errorf("failed to update online status: %v", err)
	}

	return nil
}

func GetOnlineStatus(userID int) (bool, error) {
	statement := `SELECT IsOnline FROM Chats
    WHERE (SenderID = ? OR ReceiverID = ?)
    LIMIT 1`

	var isOnline bool
	err := dbHandler.DB.QueryRow(statement, userID, userID).Scan(&isOnline)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("failed to get online status: %v", err)
	}

	return isOnline, nil
}


// func DeleteOldMessages(duration time.Duration) (int64, error) {
//     cutoff := time.Now().Add(-duration).Format("2006-01-02 15:04:05")
//     statement := `DELETE FROM Chats WHERE Sent_Time < ?`
//     result, err := dbHandler.DB.Exec(statement, cutoff)
//     if err != nil {
//         return 0, fmt.Errorf("failed to delete old messages: %v", err)
//     }
//     return result.RowsAffected()
// }



// func DeleteChat(chatID int) error {
//     statement := `DELETE FROM Chats WHERE ChatID = ?`
//     _, err := dbHandler.DB.Exec(statement, chatID)
//     if err != nil {
//         return fmt.Errorf("failed to delete chat: %v", err)
//     }
//     return nil
// }