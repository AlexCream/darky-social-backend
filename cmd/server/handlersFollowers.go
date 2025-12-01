package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

//    "encoding/json"
//    "net/http"
//    "strconv"
//
//    "github.com/julienschmidt/httprouter"

func (app *application) Follow(w http.ResponseWriter, r *http.Request) {
	followsID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	if followsID == 0 {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.FollowRequestBody
	if err := decoder.Decode(&inData); err != nil {
		app.clientError(w, http.StatusBadRequest, "Cuerpo JSON inválido")
		return
	}

	if inData.UserID == 0 {
		app.clientError(w, http.StatusBadRequest, "El cuerpo debe incluir userID")
		return
	}

	if inData.UserID == followsID {
		app.clientError(w, http.StatusBadRequest, "No puedes seguirte a ti mismo")
		return
	}

	exito, err := app.follower.InsertFollow(followsID, inData.UserID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}
	if !exito {
		app.clientError(w, http.StatusConflict, "Operación de follow no realizada")
		return
	}

	response := data.Response{
		Data: data.Success{
			Message: "Follow exitoso",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) UnFollow(w http.ResponseWriter, r *http.Request) {
	followsID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	if followsID == 0 {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	// Obtener el ID del usuario a dejar de seguir desde la URL
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	followedID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	// Ejecutar operación de unfollow
	exito, err := app.follower.DeleteFollow(followsID, followedID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}

	if !exito {
		app.clientError(w, http.StatusNotFound, "No sigues a ese usuario")
		return
	}

	response := data.Response{
		Data: data.Success{
			Message: "Unfollow exitoso",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)

}

func (app *application) countFollowers(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	followersCount, err := app.follower.GetFollowersCount(userID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.FollowerListResponse{
			Total: followersCount,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) countFolloweds(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	followersCount, err := app.follower.GetFollowingCount(userID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.FollowerListResponse{
			Total: followersCount,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) ListFollowers(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())
	idStr := params.ByName("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	// Leer ?page=x
	pageStr := r.URL.Query().Get("page")
	page := 0
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		} else {
			app.clientError(w, http.StatusBadRequest, "El parámetro 'page' debe ser un entero")
			return
		}
	}

	// 1. Obtener total de followers
	total, err := app.follower.GetFollowersCount(userID)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener el conteo de followers")
		return
	}

	// 2. Obtener lista paginada
	users, err := app.follower.GetFollowersOf(userID, page)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener la lista de followers")
		return
	}

	// 3. Construir respuesta
	response := data.Response{
		Data: data.FollowerListResponse{
			Total: total,
			Users: users,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) ListFolloweds(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())
	idStr := params.ByName("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	// Leer ?page=x
	pageStr := r.URL.Query().Get("page")
	page := 0
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		} else {
			app.clientError(w, http.StatusBadRequest, "El parámetro 'page' debe ser un entero")
			return
		}
	}

	// 1. Obtener total de followers
	total, err := app.follower.GetFollowingCount(userID)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener el conteo de followers")
		return
	}

	// 2. Obtener lista paginada
	users, err := app.follower.GetFollowedsOf(userID, page)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener la lista de followers")
		return
	}

	// 3. Construir respuesta
	response := data.Response{
		Data: data.FollowerListResponse{
			Total: total,
			Users: users,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) countFollowersMe(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	followersCount, err := app.follower.GetFollowersCount(userID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.FollowerListResponse{
			Total: followersCount,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) countFollowedsMe(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	followersCount, err := app.follower.GetFollowingCount(userID)
	if err != nil {
		app.serverError(w, err, "Error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.FollowerListResponse{
			Total: followersCount,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) ListFollowersMe(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	// Leer ?page=x
	pageStr := r.URL.Query().Get("page")
	page := 0
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		} else {
			app.clientError(w, http.StatusBadRequest, "El parámetro 'page' debe ser un entero")
			return
		}
	}

	// 1. Obtener total de followers
	total, err := app.follower.GetFollowersCount(userID)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener el conteo de followers")
		return
	}

	// 2. Obtener lista paginada
	users, err := app.follower.GetFollowersOf(userID, page)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener la lista de followers")
		return
	}

	// 3. Construir respuesta
	response := data.Response{
		Data: data.FollowerListResponse{
			Total: total,
			Users: users,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) ListFollowedsMe(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	// Leer ?page=x
	pageStr := r.URL.Query().Get("page")
	page := 0
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		} else {
			app.clientError(w, http.StatusBadRequest, "El parámetro 'page' debe ser un entero")
			return
		}
	}

	// 1. Obtener total de followers
	total, err := app.follower.GetFollowingCount(userID)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener el conteo de followers")
		return
	}

	// 2. Obtener lista paginada
	users, err := app.follower.GetFollowedsOf(userID, page)
	if err != nil {
		app.serverError(w, err, "No se pudo obtener la lista de followers")
		return
	}

	// 3. Construir respuesta
	response := data.Response{
		Data: data.FollowerListResponse{
			Total: total,
			Users: users,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}
