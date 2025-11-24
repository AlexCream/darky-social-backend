package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

func (app *application) updateUserUsername(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
	}

	username := strings.TrimSpace(inData.Username)

	if username == "" {
		app.clientError(w, http.StatusBadRequest, "El nombre del usuario no puede estar vacío")
		return
	}

	if len(username) > 50 {
		app.clientError(w, http.StatusBadRequest, "El nombre del tag no puede exceder 50 caracteres")
		return
	}

	status, err := app.profile.UpdateUsername(userID, username)

	if err != nil {
		if status == 1 {
			app.clientError(w, http.StatusConflict, err.Error())
		} else {
			app.serverError(w, err, "error interno del servidor")
		}
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Nombre modificado exitosamente a " + username,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)

}

func (app *application) updateUserDescription(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
	}

	biography := strings.TrimSpace(inData.Description)

	if len(biography) > 500 {
		app.clientError(w, http.StatusBadRequest, "La descripcion no puede exceder 500 caracteres")
		return
	}

	err = app.profile.UpdateBiography(userID, biography)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Biografia modificada correctamente",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserFullname(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
	}

	Fullname := strings.TrimSpace(inData.Fullname)

	if len(Fullname) > 100 {
		app.clientError(w, http.StatusBadRequest, "La descripcion no puede exceder 500 caracteres")
		return
	}

	err = app.profile.UpdateFullName(userID, Fullname)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Nombre actualizado correctamente a " + Fullname,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserPrivacy(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangePublic(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Estado de privacidad actualizado",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserModeview(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangeModeView(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Modo de vista actualizado",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangeNotification(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Configuracion de notificaciones actualizada",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

//func (app *application) updateUserPhoto(w http.ResponseWriter, r *http.Request) {
//	userID, err := validateSesion(app)
//}

func (app *application) searchUsers(w http.ResponseWriter, r *http.Request) {
	//	userID, err := validateSesion(app)
}

func (app *application) getUserProfile(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	if id == 0 {
		app.clientError(w, http.StatusBadRequest, "identificador de perfil incorrecto")
		return
	}

	profile, err := app.profile.GetProfile(id)

	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func validateSesion(app *application, r *http.Request) (int, error) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userID == 0 {
		return 0, fmt.Errorf("sesion no iniciada")
	}
	return userID, nil
}
