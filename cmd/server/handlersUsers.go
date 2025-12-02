package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"darky.foxowdv.net/internal/data"
)

func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var inData data.UserRegister
	err := decoder.Decode(&inData)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Datos de entrada inválidos")
		return
	}

	// Validation
	isValid, email, password, username, errMsg := app.validateRegisterData(&inData)
	if !isValid {
		app.clientError(w, http.StatusBadRequest, errMsg)
		return
	}

	exists, err := app.user.CheckUsername(username)
	if err != nil {
		app.serverError(w, err, "Error interno durante validacion de disponibilidad de username")
		return
	}

	if exists {
		app.clientError(w, http.StatusBadRequest, "Nombre de usuario ya en uso")
		return
	}

	exists, err = app.user.CheckEmail(email)
	if err != nil {
		app.serverError(w, err, "Error interno durante validacion de disponibilidad de email")
		return
	}

	if exists {
		app.clientError(w, http.StatusBadRequest, "Email en uso")
		return
	}

	// LÓGICA DE NEGOCIO
	userID, err := app.user.Register(username, password, email)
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

//	func (app *application) verifyAccount(w http.ResponseWriter, r *http.Request) {
//	   var input data.VerifyAccountUserRequestBody
//
//	   // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//	   if err := app.readJSON(w, r, &input); err != nil {
//	       app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//	       return
//	   }
//
//	   // LÓGICA DE NEGOCIO
//	   err := app.user.VerifyAccount(input.Email, input.Token)
//	   if err != nil {
//	       app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//	       return
//	   }
//
//	   // RESPUESTA EXITOSA
//	   response := data.Response{
//	       Ok: true,
//	       Data: "Cuenta verificada exitosamente",
//	       StatusCode: http.StatusOK,
//	   }
//	   app.sendJsonResponse(&response, w)
//	}
//
//	func (app *application) updateUserEmail(w http.ResponseWriter, r *http.Request) {
//	   var input data.UpdateUserEmailRequestBody
//
//	   // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
//	   if err := app.readJSON(w, r, &input); err != nil {
//	       app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
//	       return
//	   }
//
//	   // 2. VALIDACIONES ESPECÍFICAS
//	   if !models.IsValidEmailSimple(input.NewEmail) {
//	       app.errorResponse(w, "Email inválido", http.StatusBadRequest)
//	       return
//	   }
//	   if input.NewEmail == "" || input.OldEmail == "" || input.TokenSesion == "" {
//	       app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
//	       return
//	   }
//
//	   // 3. LÓGICA DE NEGOCIO
//	   err := app.user.UpdateEmail(input.NewEmail, input.OldEmail, input.TokenSesion)
//	   if err != nil {
//	       app.errorResponse(w, err.Error(), http.StatusInternalServerError)
//	       return
//	   }
//
//	   // 4. RESPUESTA EXITOSA
//	   response := data.Response{
//	       Ok: true,
//	       Data: "Correo de verificación enviado al nuevo email",
//	       StatusCode: http.StatusOK,
//	   }
//	   app.sendJsonResponse(&response, w)
//	}
func (app *application) updateUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesión no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var input data.UserPatchRequestBody
	err = decoder.Decode(&input)

	// MANEJO DE DECODIFICACIÓN (Usando auxiliar)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Error en datos de entrada")
		return
	}

	password := strings.ReplaceAll(strings.TrimSpace(input.Password), " ", "")
	passwordConfirm := strings.ReplaceAll(strings.TrimSpace(input.PasswordConfirm), " ", "")

	if password == "" {
		app.clientError(w, http.StatusBadRequest, "Se requiere una contraseña")
		return
	}

	if strings.ContainsAny(password, " ") {
		app.clientError(w, http.StatusBadRequest, "La contraseña no puede contener espacios en blanco")
		return
	}

	if len(password) > 128 {
		app.clientError(w, http.StatusBadRequest, "La contraseña no puede ser mayor a 128 caracteres")
		return
	}

	if len(password) < 8 {
		app.clientError(w, http.StatusBadRequest, "La contraseña debe de tener al menos 8 caracteres")
		return
	}

	// Password confirmation
	if password != passwordConfirm {
		app.clientError(w, http.StatusBadRequest, "Las contraseñas no coinciden")
		return
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		app.serverError(w, err, "Error interno durante la encriptacion")
		return
	}

	// LÓGICA DE NEGOCIO
	err = app.user.UpdatePassword(id, hashedPassword)
	if err != nil {
		app.serverError(w, err, "Error interno durante la actualizacion de contraseña")
		return
	}

	// RESPUESTA EXITOSA
	response := data.Response{
		Data: data.Success{
			Message: "Contraseña actualizada exitosamente",
		},
	}
	app.sendJsonResponse(w, http.StatusOK, &response)
}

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
