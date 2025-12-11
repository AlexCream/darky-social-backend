package main

import (
	"net/http"
	"strconv"
	"strings"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

func (app *application) getFeedBlogs(w http.ResponseWriter, r *http.Request) {
	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	userID, _ := validateSesion(app, r)

	status, arrayIDsPosts, err := app.blog.GetRecentPosts(offset, userID)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error con los parametros de consulta")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas posts")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray2(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener los posts del feed")
		return
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getTags(w http.ResponseWriter, r *http.Request) {
	tag := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tag")))

	TagList, err := app.tags.GetTopTags(tag)

	if err != nil {
		app.serverError(w, err, "error al generar la lista de tags")
	}

	if TagList == nil {
		app.clientError(w, http.StatusNotFound, "no hay blogs con tags de este tipo")
		return
	}

	respuesta := data.Response{
		Data: TagList,
	}

	app.sendJsonResponse(w, http.StatusOK, &respuesta)
}

func (app *application) getBlogsWitTagID(w http.ResponseWriter, r *http.Request) {
	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))
	p := httprouter.ParamsFromContext(r.Context())
	TagID, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	userID, _ := validateSesion(app, r)

	status, arrayIDsPosts, err := app.blog.GetRecentPostsWhitTagID(offset, TagID, userID)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error con los parametros de consulta")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas posts")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray2(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener los posts del feed")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}
