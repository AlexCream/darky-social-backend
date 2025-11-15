package main

import( 
	"net/http"
);

func (app *application) LoginUser(w http.ResponseWriter, r *http.Request) {
//    var input data.LoginInput
 //   var userID
 //   var username: 

 //   // DECODIFICACION DE LA ENTRADA (PASSWORD Y EMAIL)
 //   if err := app.readJSON(w, r, &input); err != nil {
 //       app.badRequestResponse(w, r, err)
 //       return
 //   }

 //   // VALIDACION DE QUE AMBOS VENGAN CON CONTENIDO
 //   if input.Email == "" || input.Password == "" {
 //       app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
 //       return
 //   }

 //   // BUSQUEDA DEL NOMBRE DE USUARIO E ID
 //   
 //   userID, username, err := sesionGetUser()

 //   if err != nil{
 //       app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
 //       return
 //   }

 //   accessToken, refreshExpiry, err := app.crypto.GenerateAccessToken(userID, username)
 //   if err != nil {
 //       app.serverErrorResponse(w, r, err)
 //       return
 //   }
 //   
 //   refreshToken, refreshExpiry, err := app.crypto.generateRefreshToken(userID, username)
 //   if err != nil {
 //       app.serverErrorResponse(w, r, err)
 //       return
 //   }
 //   
 //   // **CORRECCIÓN CRÍTICA:** Pasar el tiempo de expiración (refreshExpiry) al modelo de Tokens.
 //   // Esto es necesario para la lógica de expiración en la DB.
 //   err = app.models.Tokens.Insert(user.ID, refreshToken, refreshExpiry) 
 //   if err != nil {
 //       app.serverErrorResponse(w, r, err)
 //       return
 //   }

 //   // ENVIO DE LA RESPUESTA
 //   response := data.Response{
 //       Ok: true,
 //       Data: {
 //           "access_token": accessToken,
 //           "refresh_token": refreshToken,
 //       },
 //       StatusCode: http.StatusOK,
 //   }
 //   app.sendJsonResponse(&response, w)
}

func (app *application) logoutUser(w http.ResponseWriter, r *http.Request) {
	

}

func (app *application) refreshToken(w http.ResponseWriter, r *http.Request) {
	

}

//func (app *application) errorResponse(w http.ResponseWriter, errorMsg string) {
//    // Creamos una instancia de tu estructura de respuesta de datos
//    response := data.Response{
//        Ok:          false,
//        Error:       errorMsg,
//        StatusCode:  status,
//    }
//    
//    // Usamos tu método existente para enviar la respuesta JSON
//    app.sendJsonResponse(&response, w)
//}
