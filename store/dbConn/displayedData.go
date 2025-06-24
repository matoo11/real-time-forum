package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"
	"time"
)

type Data struct {
	UserID         int              `json:"userID"`
	Username       string           `json:"username"`
	DisplayedPosts []DisplayedPost  `json:"displayedPosts"`
	DisplayedUsers []DisplayedUsers `json:"displayedUsers"`
}

type DisplayedUsers struct {
	UserID    int    `json:"userID"`
	Username  string `json:"username"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type DisplayedPost struct {
	PostID           int                `json:"postID"`
	PosterUsername   string             `json:"posterUsername"`
	PostTime         time.Time          `json:"postTime"`
	PostText         string             `json:"postText"`
	Categories       []string           `json:"categories"`
	NumberOfLikes    int                `json:"numberOfLikes"`
	NumberOfDislikes int                `json:"numberOfDislikes"`
	Comments         []DisplayedComment `json:"comments"`
	IsLiked          bool               `json:"isLiked"`
	IsDisLiked       bool               `json:"isDisLiked"`
}

type DisplayedComment struct {
	CommentID         int       `json:"commentID"`
	PostID            int       `json:"postID"`
	CommenterUsername string    `json:"commenterUsername"`
	CommentTime       time.Time `json:"commentTime"`
	CommentText       string    `json:"commentText"`
	NumberOfLikes     int       `json:"numberOfLikes"`
	NumberOfDislikes  int       `json:"numberOfDislikes"`
	IsLiked           bool      `json:"isLiked"`
	IsDisLiked        bool      `json:"isDisLiked"`
}

func RetrieveAllDataForDisplay(userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT * FROM Posts WHERE Is_Active = 1 ORDER BY Creation_Time DESC`
	data, err := dbHandler.DB.Query(statement)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}
		for i, f := range displayCommnets {
			displayCommnets[i], _ = IsLikedComment(userID, f)
		}
		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	for i, f := range displayedPosts {
		displayedPosts[i], _ = IsLikedPost(userID, f)
	}

	return displayedPosts, nil
}

func IsLikedPost(userId int, post DisplayedPost) (DisplayedPost, error) {
	statement := `SELECT Post_like FROM Post_likes WHERE Post_ID = ? AND User_ID = ? AND Is_Active = 1`

	var isLiked *bool
	err := dbHandler.DB.QueryRow(statement, post.PostID, userId).Scan(&isLiked)

	if err != nil {
		isLiked = nil
		// fmt.Println("here")
	}
	// fmt.Println("hello")
	if isLiked == nil {
		post.IsLiked = false
		post.IsDisLiked = false
	} else if *isLiked {
		post.IsLiked = true
		post.IsDisLiked = false
	} else {
		post.IsLiked = false
		post.IsDisLiked = true
	}
	return post, nil
}

func IsLikedComment(userId int, comment DisplayedComment) (DisplayedComment, error) {
	statement := `SELECT Comment_Like FROM Comment_Likes
	WHERE Comment_ID = ? AND User_ID = ? AND Post_ID = ? AND Is_Active = 1`

	var isLiked *bool
	err := dbHandler.DB.QueryRow(statement, comment.CommentID, userId, comment.PostID).Scan(&isLiked)

	if err != nil {
		isLiked = nil
	}
	if isLiked == nil {
		comment.IsLiked = false
		comment.IsDisLiked = false
	} else if *isLiked {
		comment.IsLiked = true
		comment.IsDisLiked = false
	} else {
		comment.IsLiked = false
		comment.IsDisLiked = true
	}
	return comment, nil
}

func RetrieveAllDataForDisplayByCategory(category string, userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	categoryID, err := GetCategoryIDFromCategoryText(category)
	if err != nil {
		return nil, err
	}
	statement := `SELECT Posts.*
					FROM Posts
					JOIN Post_Categories ON Post_Categories.Post_ID = Posts.Post_ID
					WHERE Post_Categories.Category_ID = ?
					AND Posts.Is_Active = 1
					AND Post_Categories.Is_Active = 1
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, categoryID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}
		for i, f := range displayCommnets {
			displayCommnets[i], _ = IsLikedComment(userID, f)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	for i, f := range displayedPosts {
		displayedPosts[i], _ = IsLikedPost(userID, f)
	}

	return displayedPosts, nil
}

func RetrieveAllDataForDisplayByUserID(userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT *
					FROM Posts
					WHERE Is_Active = 1
					AND User_ID = ?
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, userID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}
		for i, f := range displayCommnets {
			displayCommnets[i], _ = IsLikedComment(userID, f)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	for i, f := range displayedPosts {
		displayedPosts[i], _ = IsLikedPost(userID, f)
	}

	return displayedPosts, nil
}

func RetrieveAllDataForDisplayByLikedPost(userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT Posts.*
					FROM Posts
					JOIN Post_Likes ON Post_Likes.Post_ID = Posts.Post_ID
					WHERE Post_Likes.User_ID = ?
					AND Posts.Is_Active = 1
					AND Post_Likes.Post_Like = 1
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, userID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}

		for i, f := range displayCommnets {
			displayCommnets[i], _ = IsLikedComment(userID, f)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	for i, f := range displayedPosts {
		displayedPosts[i], _ = IsLikedPost(userID, f)
	}

	return displayedPosts, nil
}

func GetCategoriesByPostID(postID int) ([]string, error) {
	var categories []string
	statement := `SELECT Category_ID FROM Post_Categories WHERE Is_Active = 1 AND Post_ID = ?`
	data, err := dbHandler.DB.Query(statement, postID)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	for data.Next() {
		var categoryID int
		err := data.Scan(
			&categoryID)
		if err != nil {
			return nil, err
		}
		categoryText, err := GetCategoryTextFromCategoryID(categoryID)
		if err != nil {
			return nil, err
		}
		categories = append(categories, categoryText)
	}
	return categories, nil
}

func GetCategoryTextFromCategoryID(categoryID int) (string, error) {
	statement := `SELECT Category_Text FROM Categories WHERE Category_ID = ?`

	var categoryText string
	err := dbHandler.DB.QueryRow(statement, categoryID).Scan(&categoryText)

	if err == sql.ErrNoRows {
		return "", fmt.Errorf("no category found with id: %v", categoryID)
	}
	if err != nil {
		return "0", err
	}
	return categoryText, nil
}

func PostLikesCount(postID int) (int, error) {
	var postLikesCount int
	statement := `SELECT COUNT(*) FROM Post_Likes WHERE Post_ID = ? AND Post_Like = 1 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID).Scan(&postLikesCount)
	if err != nil {
		return 0, err
	}
	return postLikesCount, nil
}

func PostDislikesCount(postID int) (int, error) {
	var postDislikesCount int
	statement := `SELECT COUNT(*) FROM Post_Likes WHERE Post_ID = ? AND Post_Like = 0 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID).Scan(&postDislikesCount)
	if err != nil {
		return 0, err
	}
	return postDislikesCount, nil
}

func CommentLikesCount(postID, commentID int) (int, error) {
	var commentLikesCount int
	statement := `SELECT COUNT(*) FROM Comment_Likes WHERE Post_ID = ? AND Comment_ID = ? AND Comment_Like = 1 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID, commentID).Scan(&commentLikesCount)
	if err != nil {
		return 0, err
	}
	return commentLikesCount, nil
}

func CommentDislikesCount(postID, commentID int) (int, error) {
	var commentDislikesCount int
	statement := `SELECT COUNT(*) FROM Comment_Likes WHERE Post_ID = ? AND Comment_ID = ? AND Comment_Like = 0 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID, commentID).Scan(&commentDislikesCount)
	if err != nil {
		return 0, err
	}
	return commentDislikesCount, nil
}
