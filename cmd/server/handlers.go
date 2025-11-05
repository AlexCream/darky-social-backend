package main

import (
	"net/http"

	"darky.foxowdv.net/internal/data"
)


func (app *application) hello(w http.ResponseWriter, r *http.Request) {

	//decoder := json.NewDecoder(r.Body)
	//var inData data.DataHello;

	//err := decoder.Decode(&inData)
	//if err != nil {
	//	app.serverError(w, err)
	//}

	response := data.Response{}

	userslist, err := app.user.GetUsers()

	if err != nil {
		response.Ok = false;
		response.StatusCode = http.StatusInternalServerError
		app.sendJsonResponse(&response, w)
		return 
	}

	response.Ok = true;
	response.Data = userslist;
	response.StatusCode = http.StatusOK
	app.sendJsonResponse(&response, w)
}

