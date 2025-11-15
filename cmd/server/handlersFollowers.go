package main

import (
//    "encoding/json"
//    "net/http"
//    "strconv"
//
//    "github.com/julienschmidt/httprouter"
)

//func (app *application) countFollowers(w http.ResponseWriter, r *http.Request) {
//    // OBTENCION DEL PARAMETRO DE LA URL
//    params := httprouter.ParamsFromContext(r.Context())
//    idStr := params.ByName("id")
//    // SE CONVIERTE EL PARAMTERO ID A ENTERO
//    id, err := strconv.Atoi(idStr)
//    if err != nil {
//        app.serverError(w, "ID inválido", http.StatusBadRequest)
//		app.errorResponse(w, err)
//        return
//    }
//    // LLAMADA AL MODELO PARA OBTENER LA CANTIDAD DE SEGUIDORES
//    count, err := app.models.Followers.CountByUserID(id)
//    if err != nil {
//        app.serverError(w, "Error del servidor", http.StatusInternalServerError)
//		app.errorResponse(w, err)
//        return
//    }
//
//	response := data.Response{}
//
//	response.Ok = true;
//	response.Data = count;
//	response.StatusCode = http.StatusOK
//	app.sendJsonResponse(&response, w)
//}
