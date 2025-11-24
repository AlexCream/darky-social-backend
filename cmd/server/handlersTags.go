package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"darky.foxowdv.net/internal/data"
)

//	"net/http"
//	"darky.foxowdv.net/internal/data"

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
	tagID, err := app.tags.Insert(tagName)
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

}

func (app *application) updateTagDescription(w http.ResponseWriter, r *http.Request) {

}

func (app *application) updateTagIcon(w http.ResponseWriter, r *http.Request) {

}

func (app *application) deleteTag(w http.ResponseWriter, r *http.Request) {

}

func isAdmin(app *application, userID int) error {

	if userID == 0 {
		return fmt.Errorf("sesion no iniciada")
	}

	/*admin, err := app.user.GetAdminStatus(userID)

	if err != nil {
		return err
	}

	if !admin {
		return fmt.Errorf("funcion no autorizada para el usuario")
	}
	*/

	return nil
}

/*
	router.Handler(http.MethodPost, "/api/admin/tags", dynamic.ThenFunc(app.createTag))
	router.Handler(http.MethodGet, "/api/admin/tags", dynamic.ThenFunc(app.listTags))
	router.Handler(http.MethodGet, "/api/admin/tags/:id", dynamic.ThenFunc(app.getTag))
	router.Handler(http.MethodPatch, "/api/admin/tags/:id/description", dynamic.ThenFunc(app.updateTagDescription))
	router.Handler(http.MethodPatch, "/api/admin/tags/:id/icon", dynamic.ThenFunc(app.updateTagIcon))
	router.Handler(http.MethodDelete, "/api/admin/tags/:id", dynamic.ThenFunc(app.deleteTag))
*/
