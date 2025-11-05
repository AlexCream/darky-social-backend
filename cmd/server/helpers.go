package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"encoding/json"
	"time"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	

	"darky.foxowdv.net/internal/data"

)


func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}


func (app *application) serverError(w http.ResponseWriter, err error) {
	trace := fmt.Sprintf("%s\n%s", err.Error(), debug.Stack())
	app.errorLog.Output(2, trace)

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (app *application) generateJWT(id int, user string) (string, error) {
	expirationTime := time.Now().Add((24 * 7) * time.Hour)
	claims := &data.Claims{
		User: user,
		Id: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(app.jwtKey)
}

func (app * application) validateToken(token string, w http.ResponseWriter) (*data.Claims, error) {
	reqToken := strings.Split(token, " ")[1]
	claims := &data.Claims{}

	tkn, err := jwt.ParseWithClaims(reqToken, claims, func(t *jwt.Token) (interface{}, error) {
		return app.jwtKey, nil
	})

	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			http.Error(w, "Unauthorized access: invalid signature", http.StatusUnauthorized)
			return nil, err
		}
		http.Error(w, "Unauthorized access: invalid token", http.StatusUnauthorized)
		return nil, err
	}

	if !tkn.Valid {
		http.Error(w, "Unauthorized access: token not valid", http.StatusUnauthorized)
		return nil, err

	}
	return claims, nil
}


func (app *application) notFound(w http.ResponseWriter) {
	app.clientError(w, http.StatusNotFound)
}


func (app * application) sendJsonResponse(response *data.Response, w http.ResponseWriter) {

	jsonData, err := json.Marshal(&response)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(jsonData))
}


