package data

import (
	"github.com/golang-jwt/jwt/v5"
)	

// General
type Response struct {
	Data        interface{} `json:"data,omitempty"`
	Error       string      `json:"error,omitempty"`
}

type Success struct {
	Id			string 	`json:"id"`
	Message		string 	`json:"message"`
}



type DataHello struct {
	API_KEY			string	`json:"API_KEY"`
	Name string		`json:"name"`
}

type Claims struct {	
	Id		int			`json:"id"`
	User 	string 		`json:"user"`
	jwt.RegisteredClaims
}

type UserRegister struct {
	Username string		`json:"username"`
	Email string		`json:"email"`
	Password string		`json:"password"`
}

type UserLogin struct {
	Email string		`json:"email"`
	Password string		`json:"password"`
}

