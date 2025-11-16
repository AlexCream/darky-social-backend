package main

import (
	"encoding/json"
	"net/http"

	"darky.foxowdv.net/internal/data"
)

func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var inData data.UserRegister
	err := decoder.Decode(&inData)
	if err != nil {
		app.serverError(w, err, "Datos de entrada inválidos")
		return
	}

	// Validation
	isValid, errMsg := app.validateRegisterData(&inData)
	if !isValid {
		app.clientError(w, http.StatusBadRequest, errMsg)
		return
	}

	exists, err := app.user.CheckUsername(inData.Username)
	if err != nil {
		app.serverError(w, err, "Error interno durante validacion")
		return
	}

	if exists {
		app.clientError(w, http.StatusBadRequest, "Nombre de usuario ya en uso")
		return
	}

	exists, err = app.user.CheckEmail(inData.Email)
	if err != nil {
		app.serverError(w, err, "Error interno durante validacion")
		return
	}

	if exists {
		app.clientError(w, http.StatusBadRequest, "Email en uso")
		return
	}

	// LÓGICA DE NEGOCIO
	userID, err := app.user.Register(inData)
	if err != nil {
		app.serverError(w, err, "Error interno durante el registro")
		return
	}

	// RESPUESTA EXITOSA (No se puede auxiliar porque varía mucho)
	response := data.Response{
		Data: data.Success{
			Id:      userID,
			Message: "Usuario resgistrado correctamente",
		},
	}

	app.sendJsonResponse(w, http.StatusCreated, &response)
}

//
//func (app *application) verifyAccount(w http.ResponseWriter, r *http.Request) {
//    var input data.VerifyAccountUserRequestBody
//
//    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//    if err := app.readJSON(w, r, &input); err != nil {
//        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//        return
//    }
//
//    // LÓGICA DE NEGOCIO
//    err := app.user.VerifyAccount(input.Email, input.Token)
//    if err != nil {
//        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//        return
//    }
//
//    // RESPUESTA EXITOSA
//    response := data.Response{
//        Ok: true,
//        Data: "Cuenta verificada exitosamente",
//        StatusCode: http.StatusOK,
//    }
//    app.sendJsonResponse(&response, w)
//}
//
//func (app *application) updateUserEmail(w http.ResponseWriter, r *http.Request) {
//    var input data.UpdateUserEmailRequestBody
//
//    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//    if err := app.readJSON(w, r, &input); err != nil {
//        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//        return
//    }
//
//    // 2. VALIDACIONES ESPECÍFICAS
//    if !models.IsValidEmailSimple(input.NewEmail) {
//        app.errorResponse(w, "Email inválido", http.StatusBadRequest)
//        return
//    }
//    if input.NewEmail == "" || input.OldEmail == "" || input.TokenSesion == "" {
//        app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
//        return
//    }
//
//    // 3. LÓGICA DE NEGOCIO
//    err := app.user.UpdateEmail(input.NewEmail, input.OldEmail, input.TokenSesion)
//    if err != nil {
//        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//        return
//    }
//
//    // 4. RESPUESTA EXITOSA
//    response := data.Response{
//        Ok: true,
//        Data: "Correo de verificación enviado al nuevo email",
//        StatusCode: http.StatusOK,
//    }
//    app.sendJsonResponse(&response, w)
//}
//
//func (app *application) updateUserPassword(w http.ResponseWriter, r *http.Request) {
//    var input data.UpdateUserPasswordRequestBody
//
//    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//    if err := app.readJSON(w, r, &input); err != nil {
//        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//        return
//    }
//
//    // VALIDACIONES ESPECÍFICAS
//    if input.NewPassword == "" || input.OldPassword == "" || input.Email == "" {
//        app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
//        return
//    }
//
//    // LÓGICA DE NEGOCIO
//    err := app.user.UpdatePass(input.NewPassword, input.OldPassword, input.Email)
//    if err != nil {
//        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//        return
//    }
//
//    // RESPUESTA EXITOSA
//    response := data.Response{
//        Ok: true,
//        Data: "Correo de verificación enviado al email del usuario",
//        StatusCode: http.StatusOK,
//    }
//    app.sendJsonResponse(&response, w)
//}
//
//func (app *application) deleteUser(w http.ResponseWriter, r *http.Request) {
//    var input data.DeleterUserRequestBody
//
//    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//    if err := app.readJSON(w, r, &input); err != nil {
//        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//        return
//    }
//
//    // LÓGICA DE NEGOCIO
//    err := app.user.DeleteUser(input.Email, input.Password)
//    if err != nil {
//        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//        return
//    }
//    // RESPUESTA EXITOSA
//    response := data.Response{
//        Ok: true,
//        Data: "Usuario eliminado exitosamente",
//        StatusCode: http.StatusOK,
//    }
//    app.sendJsonResponse(&response, w)
//}
//
//func (app *application) VerifyUpdateUser(w http.ResponseWriter, r *http.Request) {
//    var input data.VerifyAccountUserRequestBody
//
//    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//    if err := app.readJSON(w, r, &input); err != nil {
//        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//        return
//    }
//    // LÓGICA DE NEGOCIO
//    err := app.user.VerifyUpdate(input.Email, input.Token)
//    if err != nil {
//        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//        return
//    }
//    // RESPUESTA EXITOSA
//    response := data.Response{
//        Ok: true,
//        Data: "Actualización verificada exitosamente se recomienda iniciar sesión de nuevo",
//        StatusCode: http.StatusOK,
//    }
//    app.sendJsonResponse(&response, w)
//}
//
