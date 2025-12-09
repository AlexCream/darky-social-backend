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

func (app *application) createTag(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	err := isAdmin(app, userID)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.TagRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "Formato de datos no corrrecto")
		return
	}

	tagName := strings.TrimSpace(inData.TagName)

	if tagName == "" {
		app.clientError(w, http.StatusBadRequest, "El nombre del tag no puede estar vacío")
		return
	}

	if len(tagName) > 100 {
		app.clientError(w, http.StatusBadRequest, "El nombre del tag no puede exceder 100 caracteres")
		return
	}

	// Ahora sí puedes insertarlo
	tagID, _, err := app.tags.Insert(tagName)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(tagID),
			Message: "Tag insertado exitosamente",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) listTags(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	err := isAdmin(app, userID)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.TagRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "Formato de datos no corrrecto")
		return
	}

	tagName := strings.TrimSpace(inData.TagName)

	if tagName == "" {
		app.clientError(w, http.StatusBadRequest, "El nombre del tag no puede estar vacío")
		return
	}

	if len(tagName) > 100 {
		app.clientError(w, http.StatusBadRequest, "El nombre del tag no puede exceder 100 caracteres")
		return
	}

	// Ahora sí puedes insertarlo
	tagID, err := app.tags.GetIDByName(tagName)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(tagID),
			Message: "Tag insertado exitosamente",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getTag(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	err := isAdmin(app, userID)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	if id == 0 {
		app.clientError(w, http.StatusBadRequest, "identificador de tag incorrecto")
		return
	}

	// Funcionalidad no implementada en el modelo todavía
	app.clientError(w, http.StatusNotImplemented, "Funcionalidad no implementada")
}

func (app *application) updateTagDescription(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	err := isAdmin(app, userID)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	if id == 0 {
		app.clientError(w, http.StatusBadRequest, "identificador de tag incorrecto")
		return
	}

	// Leer body (esperando { "description": "..." })
	decoder := json.NewDecoder(r.Body)
	var inData struct {
		Description string `json:"description"`
	}
	err = decoder.Decode(&inData)
	if err != nil {
		app.serverError(w, err, "Formato de datos no corrrecto")
		return
	}

	// Funcionalidad no implementada en el modelo todavía
	app.clientError(w, http.StatusNotImplemented, "Funcionalidad no implementada")
}

/*
	func (app *application) updateTagIcon(w http.ResponseWriter, r *http.Request) {
		userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
		err := isAdmin(app, userID)
		if err != nil {
			app.serverError(w, err, err.Error())
			return
		}

		p := httprouter.ParamsFromContext(r.Context())
		id, err := strconv.Atoi(p.ByName("id"))

		if err != nil {
			app.serverError(w, err, "error interno del servidor")
			return
		}

		if id == 0 {
			app.clientError(w, http.StatusBadRequest, "identificador de tag incorrecto")
			return
		}

		// Leer body (esperando { "icon": "..." })
		decoder := json.NewDecoder(r.Body)
		var inData struct {
			Icon string `json:"icon"`
		}
		err = decoder.Decode(&inData)
		if err != nil {
			app.serverError(w, err, "Formato de datos no corrrecto")
			return
		}

		// Funcionalidad no implementada en el modelo todavía
		app.clientError(w, http.StatusNotImplemented, "Funcionalidad no implementada")
	}
*/
func (app *application) deleteTag(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	err := isAdmin(app, userID)
	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	if id == 0 {
		app.clientError(w, http.StatusBadRequest, "identificador de tag incorrecto")
		return
	}

	// Funcionalidad no implementada en el modelo todavía
	app.clientError(w, http.StatusNotImplemented, "Funcionalidad no implementada")
}

func isAdmin(app *application, userID int) error {

	if userID == 0 {
		return fmt.Errorf("sesion no iniciada")
	}

	admin, err := app.user.GetAdminStatus(userID)

	if err != nil {
		return err
	}

	if !admin {
		return fmt.Errorf("funcion no autorizada para el usuario")
	}

	return nil
}

func validateSesion(app *application, r *http.Request) (int, error) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userID == 0 {
		return 0, fmt.Errorf("sesion no iniciada")
	}
	return userID, nil
}
