package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"darky.foxowdv.net/internal/data"
)

func (app *application) clientError(w http.ResponseWriter, status int, message string) {

	response := &data.Response{
		Error: message,
	}

	app.sendJsonResponse(w, status, response)
}

func (app *application) serverError(w http.ResponseWriter, err error, message string) {
	trace := fmt.Sprintf("%s\n%s", err.Error(), debug.Stack())
	app.errorLog.Output(2, trace)

	response := &data.Response{
		Error: message,
	}

	app.sendJsonResponse(w, http.StatusInternalServerError, response)
}

func (app *application) generateJWT(id int, user string) (string, error) {
	expirationTime := time.Now().Add((24 * 7) * time.Hour)
	claims := &data.Claims{
		User: user,
		Id:   id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(app.jwtKey)
}

func (app *application) validateToken(token string, w http.ResponseWriter) (*data.Claims, error) {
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
	app.clientError(w, http.StatusNotFound, "No encontrado")
}

func (app *application) sendJsonResponse(w http.ResponseWriter, statusCode int, response *data.Response) {
	jsonData, err := json.Marshal(&response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Error al codificar la respuesta"}`))
		app.errorLog.Output(2, err.Error())
		return
	}

	w.WriteHeader(statusCode)
	w.Write(jsonData)
}

func validateSesion(app *application, r *http.Request) (int, error) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userID == 0 {
		return 0, fmt.Errorf("sesion no iniciada")
	}
	return userID, nil
}
