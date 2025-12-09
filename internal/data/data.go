package data

import (
	"time"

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
	Username        string `json:"username,omitempty"`
	Description     string `json:"description,omitempty"`
	Fullname        string `json:"fullname,omitempty"`
	Password        string `json:"password,omitempty"`
	PasswordConfirm string `json:"passwordConfirm,omitempty"`
}

type Profile struct {
	UserID         int     `json:"user_id"`
	Email          string  `json:"email"`
	Username       string  `json:"username"`
	ProfilePicture *string `json:"profilepicture"`
	Biography      *string `json:"biography"`
}

type NewBlog struct {
	Title       string   `bson:"title" json:"title"`
	Description string   `bson:"description" json:"description"`
	ContentBody string   `bson:"content_body" json:"content_body"`
	Tags        []string `bson:"tags" json:"tags"`
}

type Blog struct {
	// primitive.ObjectID se maneja automáticamente como el _id de Mongo
	ID string `bson:"_id,omitempty" json:"id"`

	AuthorID    int          `bson:"author_id" json:"author_id"`
	Title       string       `bson:"title" json:"title"`
	Description string       `bson:"description" json:"description"`
	ContentBody string       `bson:"content_body" json:"content_body"`
	Tags        []string     `bson:"tags" json:"tags"`
	State       bool         `bson:"status" json:"status"`
	Metadata    BlogMetadata `bson:"metadata" json:"metadata"`
}

type BlogMetadata struct {
	Views        int       `bson:"views" json:"views"`
	TotalScore   int       `bson:"total_score" json:"total_score"`
	TotalReports int       `bson:"total_reports" json:"total_reports"`
	Dates        BlogDates `bson:"dates" json:"dates"`
}

type BlogDates struct {
	// El driver convierte time.Time a ISODate en MongoDB
	PublishedAt time.Time `bson:"published_at" json:"published_at"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

type FeedBlogsResponse struct {
	Total int      `json:"total"`
	Blogs []string `json:"blogs,omitempty"`
}
