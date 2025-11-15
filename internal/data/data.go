package data

import (
	"github.com/golang-jwt/jwt/v5"
)	

// General
type Response struct {
	Ok	 		bool 		`json:"ok"`
	StatusCode  int 		`json:"status_code"`
	Data        interface{} `json:"data,omitempty"`
	Error       string      `json:"error,omitempty"`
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