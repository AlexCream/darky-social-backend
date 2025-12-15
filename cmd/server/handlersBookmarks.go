package main

import (
	"net/http"
	"strconv"
	"strings"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

func (app *application) addBookmark(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "debes iniciar sesion para acceder")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	status, err := app.blog.GetBlogStatusByID(idStr)

	if err != nil {
		app.clientError(w, http.StatusNotFound, "El blog no existe")
		return
	}

	if !status {
		app.clientError(w, http.StatusUnauthorized, "El blog no está publicado")
		return
	}

	err = app.bookmark.SqlAddBookmark(id, idStr)

	if err != nil {
		app.serverError(w, err, "error al agregar la bookmark a la base de datos")
		return
	}

	respuesta := data.Response{Data: data.Success{Id: idStr, Message: "Blog añadido correctamente a tus bookmarks"}}

	app.sendJsonResponse(w, http.StatusOK, &respuesta)
}

func (app *application) getBookmarks(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "debes iniciar sesion para acceder a las bookmarks")
		return
	}

	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	status, arrayIDsPosts, err := app.bookmark.SqlGetBookmarks(id, offset)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error con los parametros de consulta")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas bookmarks")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener tus bookmarks")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) deleteBookmark(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "debes iniciar sesion para acceder")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	err = app.bookmark.SqlDeleteBookmark(id, idStr)

	if err != nil {
		app.serverError(w, err, "error al eliminar la bookmark")
		return
	}

	respuesta := data.Response{Data: data.Success{Id: idStr, Message: "Blog eliminado correctamente de tus bookmarks"}}

	app.sendJsonResponse(w, http.StatusOK, &respuesta)
}

/*
	router.Handler(http.MethodPost, "/api/blog/me/bookmark/:id", dynamic.ThenFunc(app.addBookmark))
	router.Handler(http.MethodGet, "/api/blog/me/bookmark/", dynamic.ThenFunc(app.getBookmark))
	router.Handler(http.MethodDelete, "/api/blog/me/bookmark/:id", dynamic.ThenFunc(app.deleteBookmark))
*/
