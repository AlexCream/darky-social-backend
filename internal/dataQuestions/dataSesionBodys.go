package dataBody

type LoginInput struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type RefreshInput struct {
    RefreshToken string `json:"refresh_token"`
}