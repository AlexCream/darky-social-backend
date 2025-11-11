package data

import (
	"github.com/golang-jwt/jwt/v5"
)	

// General
type Response struct {
	Ok	 		bool 		`json:"ok"`
	Data		interface{} `json:"data"`
	Error 		string 		`json:"error"`
	StatusCode  int 		`json:"status_code"`
}

type DataHello struct {
	API_KEY			string	`json:"API_KEY"`
	Name string		`json:"name"`
}

/*
type DataUser struct {
	Id				int		`json:"id"`
	Email string		`json:"email"`
}
*/

type Claims struct {	
	Id		int			`json:"id"`
	User 	string 		`json:"user"`
	jwt.RegisteredClaims
}
