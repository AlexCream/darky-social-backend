package main

import (
	"net/http"

)


func (app *application) hello(w http.ResponseWriter, r *http.Request) {

	//decoder := json.NewDecoder(r.Body)
	//var inData data.DataHello;

	//err := decoder.Decode(&inData)
	//if err != nil {
	//	app.serverError(w, err)
	//}

//	response := data.Response{}
//
//	response.Ok = true;
//	response.Data = "HOLA";
//	response.StatusCode = http.StatusOK
//	app.sendJsonResponse(&response, w)
}

