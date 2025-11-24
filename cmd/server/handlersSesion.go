package main

import (
	"encoding/json"
	"net/http"

	"darky.foxowdv.net/internal/data"
)

func (app *application) loginUser(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var inData data.UserLogin
	err := decoder.Decode(&inData)
	if err != nil {
		app.serverError(w, err, "Datos de entrada inválidos")
		return
	}

	success, id, err := app.user.Login(inData)
	if err != nil {
		app.serverError(w, err, "Error interno durante validacion")
		return
	}

	if !success {
		app.clientError(w, http.StatusBadRequest, "El correo o la contraseña son incorrectos")
		return
	}

	// Renew token yk type shit
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, err, "Error al renovar sesión")
		return
	}

	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)

	//NOTE: change, dont really need to send anything but yk, just something saying that it was succesful yk
	response := data.Response{
		Data: data.Success{
			Message: "Logeado",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) logoutUser(w http.ResponseWriter, r *http.Request) {
	err := app.sessionManager.Destroy(r.Context())
	if err != nil {
		app.serverError(w, err, "Error al cerrar sesión")
		return
	}

	response := data.Response{
		Data: data.Success{
			Message: "Sesión cerrada exitosamente",
		},
	}
	app.sendJsonResponse(w, http.StatusOK, &response)
}


func (app *application) checkSession(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
    if userID == "" {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    w.WriteHeader(http.StatusOK)
}


func (app *application) refreshToken(w http.ResponseWriter, r *http.Request) {

}
