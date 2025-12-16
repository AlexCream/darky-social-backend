package main

import (
	"net/http"
	"strconv"
	"strings"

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

	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	followedID, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "El parámetro 'id' debe ser un entero")
		return
	}

	if followedID == followsID {
		app.clientError(w, http.StatusBadRequest, "No puedes seguirte a ti mismo")
		return
	}

	exito, err := app.follower.InsertFollow(followsID, followedID)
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
		app.clientError(w, http.StatusUnauthorized, "Debes inciar sesion")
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

	if err != nil || userID == 0 {
		app.clientError(w, http.StatusUnauthorized, "El parámetro 'id' debe ser un entero")
		return
	}

	// Leer ?page=x
	pageStr := r.URL.Query().Get("off")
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

func (app *application) GetBlogsOfFolloweds(w http.ResponseWriter, r *http.Request) {
	userID, _ := validateSesion(app, r)

	if userID == 0 {
		app.clientError(w, http.StatusUnauthorized, "no haz iniciado sesion")
		return
	}

	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	blogs, err := app.follower.GetBlogsOfFolloweds(userID, offset)

	if len(blogs) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas blogs")
		return
	}

	if err != nil {
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray(blogs)

	if err != nil {
		app.serverError(w, err, "error al obtener los blogs de tus seguidos")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}
