package main

import (
	"encoding/json"
	"net/http"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

func (app *application) reactToBlog(w http.ResponseWriter, r *http.Request) {
	myID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	if myID == 0 {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	postID := p.ByName("id")

	decoder := json.NewDecoder(r.Body)
	var inData data.ReactionBody
	err := decoder.Decode(&inData)

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "body de la peticion invalido")
		return
	}

	if inData.Stars > 5 || inData.Stars < 0 {
		app.clientError(w, http.StatusBadRequest, "cantidad de estrellas invalida, deben ser entre 0-5")
		return
	}

	score, err := app.blog.AddOrUpdateReaction(myID, inData.Stars, postID)

	if err != nil {
		app.serverError(w, err, "Error interno del servidor al postear la reaccion")
		return
	}

	err = app.mongoClient.UpdateBlogScore(score, postID)

	if err != nil {
		app.serverError(w, err, "Error interno del servidor al actualizar el score del blog")
		return
	}

	response := data.Response{
		Data: data.NewBlogScore{
			Stars: score,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

//router.Handler(http.MethodDelete, "/api/blog/:id/me/reaction", dynamic.ThenFunc(app.removeBlogReaction))
