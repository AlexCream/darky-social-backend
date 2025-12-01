package data

import (
	"github.com/golang-jwt/jwt/v5"
)

// General
type Response struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

type Success struct {
	Id      string `json:"id,omitempty"`
	Message string `json:"message"`
}

type DataHello struct {
	API_KEY string `json:"API_KEY"`
	Name    string `json:"name"`
}

type Claims struct {
	Id   int    `json:"id"`
	User string `json:"user"`
	jwt.RegisteredClaims
}

type UserRegister struct {
	Username        string `json:"username"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"passwordConfirm"`
}

type UserLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// estructrura de devolucion para los seguidores
type FollowRequestBody struct {
	UserID int `json:"userID"`
}

type FollowerListResponse struct {
	Total int              `json:"total"`
	Users []FollowUserList `json:"users,omitempty"`
}

type FollowUserList struct {
	ID       int     `json:"user_id"`
	Username string  `json:"username"`
	Picture  *string `json:"picture"`
}

// estructuras para los tags
type TagRequestBody struct {
	TagName string `json:"tagName"`
}

// estructuras par alos users
type UserPatchRequestBody struct {
	Username    string `json:"username,omitempty"`
	Description string `json:"description,omitempty"`
	Fullname    string `json:"fullname,omitempty"`
}

type Profile struct {
	ID             int     `json:"ID,omitempty"`
	Username       string  `json:"username"`
	ProfilePicture *string `json:"profilepicture"`
	FullName       *string `json:"fullname"`
	Biography      *string `json:"biography"`
}

/*
type Blog struct {
  BlogID ObjectID `json:"_id"`,
  AuthorID int `json:"author_id"`,
  Title string `json:"title"`,
  Slug string[] `json:"slug"`,
  Content_Body string `json:"content_body"`,
  Tags []string `json:"tags"`,
  State

  "state": "published",
  "metadata": {
    "views": 0,
    "total_score": 0,
    "total_reports": 0
  },
  "dates": {
    "published_at": {
      "$date": "2025-11-30T12:00:00.000Z"
    },
    "created_at": {
      "$date": "2025-11-30T12:00:00.000Z"
    },
    "updated_at": {
      "$date": "2025-11-30T12:00:00.000Z"
    }
  }
}

type ObjectID struct {
	BlogID string `json:"$oid"`
}
*/
