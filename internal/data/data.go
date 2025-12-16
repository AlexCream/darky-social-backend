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
	Username  string `json:"username,omitempty"`
	Biography string `json:"biography,omitempty"`
}

type PasswordPatchBody struct {
	Password        string `json:"password"`
	PasswordConfirm string `json:"passwordConfirm"`
}

type Profile struct {
	UserID         int     `json:"user_id"`
	Email          string  `json:"email"`
	Username       string  `json:"username"`
	ProfilePicture *string `json:"profilepicture"`
	Biography      *string `json:"biography"`
	Followeds      int     `json:"followeds"`
	Following      int     `json:"following"`
	Rating         float32 `json:"rating"`
	FollowedByMe   bool    `json:"followed_by_me", omitempty`
}

type ProfileMe struct {
	Email         string `json:"email"`
	Notifications bool   `json:"notifications"`
	Public        bool   `json:"public"`
	ModeView      bool   `json:"modeview"`
}

type NewBlog struct {
	Title       string   `bson:"title" json:"title"`
	Description string   `bson:"description" json:"description"`
	ContentBody string   `bson:"content_body" json:"content_body"`
	Tags        []string `bson:"tags" json:"tags"`
}

type Blog struct {
	// primitive.ObjectID se maneja automáticamente como el _id de Mongo
	ID          string       `bson:"_id,omitempty" json:"id"`
	AuthorID    int          `bson:"author_id" json:"author_id"`
	Title       string       `bson:"title" json:"title"`
	Description string       `bson:"description" json:"description"`
	ContentBody string       `bson:"content_body" json:"content_body"`
	Tags        []string     `bson:"tags" json:"tags"`
	State       bool         `bson:"status" json:"status"`
	Reaction    int          `bson:"reactions" json:"myreaction",omitempty`
	Metadata    BlogMetadata `bson:"metadata" json:"metadata"`
}

type BlogMetadata struct {
	Views        int       `bson:"views" json:"views"`
	TotalScore   float32   `bson:"total_score" json:"total_score"`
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

type ReactionBody struct {
	Stars int `json:"stars"`
}

type FeedBody struct {
	// primitive.ObjectID se maneja automáticamente como el _id de Mongo
	ID          string   `bson:"_id" json:"id"`
	AuthorID    int      `bson:"author_id" json:"author_id"`
	AuthorName  string   `bson:"authorname" json:"authorname"`
	Title       string   `bson:"title" json:"title"`
	Description string   `bson:"description" json:"description"`
	Stars       float32  `bson:"stars" json:"stars"`
	MyReaction  int      `bson:"myreaction" json:"myreaction"`
	Favorite    bool     `bson:"favorite" json:"favorite"`
	Tags        []string `bson:"tags" json:"tags"`
}

type TagData struct {
	ID      int    `json:"id"`
	TagName string `json:"tag"`
	Used    int    `json:"published"`
}

type RecentPost struct {
	ID         string
	Rating     float32
	AuthorName string
	MyReaction int
	Favorite   bool
}

type PostByTitle struct {
	ID         string  `bson:"_id" json:"id"`
	AuthorID   int     `bson:"author_id" json:"author_id"`
	AuthorName string  `bson:"authorname" json:"authorname"`
	Title      string  `bson:"title" json:"title"`
	Stars      float32 `bson:"stars" json:"stars"`
}

type NewBlogScore struct {
	Stars float32 `bson:"stars" json:"stars"`
}

type SmallProfileByUsername struct {
	ID             int     `json:"id"`
	Username       string  `json:"authorname"`
	ProfilePicture *string `json:"profilepicture"`
	FollowedByMe   bool    `json:"followed_by_me"`
}
