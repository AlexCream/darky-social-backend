package handlers

import (
	"net/http"
	"darky.foxowdv.net/internal/data"
	"darky.foxowdv.net/internal/userModel"
	"encoding/json"
)

func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
    var input data.RegisterUserRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        // La lógica de registro de error ya está en readJSON, solo enviamos la respuesta.
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }

    // VALIDACIONES ESPECÍFICAS
    if !models.IsValidEmailSimple(input.Email) {
        app.errorResponse(w, "Email inválido", http.StatusBadRequest)
        return
    }

    if input.Email == "" || input.Password == "" || input.Username == "" {
        app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
        return
    }
    
    // LÓGICA DE NEGOCIO
    err := app.user.Insert(input.Email, input.Password, input.Username) 
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // RESPUESTA EXITOSA (No se puede auxiliar porque varía mucho)
    response := data.Response{
        Ok: true,
        StatusCode: http.StatusCreated,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) verifyAccount(w http.ResponseWriter, r *http.Request) {
    var input data.VerifyAccountUserRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }
    
    // LÓGICA DE NEGOCIO
    err := app.user.VerifyAccount(input.Email, input.Token)
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // RESPUESTA EXITOSA
    response := data.Response{
        Ok: true,
        Data: "Cuenta verificada exitosamente",
        StatusCode: http.StatusOK,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) updateUserEmail(w http.ResponseWriter, r *http.Request) {
    var input data.UpdateUserEmailRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }

    // 2. VALIDACIONES ESPECÍFICAS
    if !models.IsValidEmailSimple(input.NewEmail) {
        app.errorResponse(w, "Email inválido", http.StatusBadRequest)
        return
    }
    if input.NewEmail == "" || input.OldEmail == "" || input.TokenSesion == "" {
        app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
        return
    }

    // 3. LÓGICA DE NEGOCIO
    err := app.user.UpdateEmail(input.NewEmail, input.OldEmail, input.TokenSesion)
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // 4. RESPUESTA EXITOSA
    response := data.Response{
        Ok: true,
        Data: "Correo de verificación enviado al nuevo email",
        StatusCode: http.StatusOK,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) updateUserPassword(w http.ResponseWriter, r *http.Request) {
    var input data.UpdateUserPasswordRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }

    // VALIDACIONES ESPECÍFICAS
    if input.NewPassword == "" || input.OldPassword == "" || input.Email == "" {
        app.errorResponse(w, "Campos obligatorios faltantes", http.StatusBadRequest)
        return
    }

    // LÓGICA DE NEGOCIO
    err := app.user.UpdatePass(input.NewPassword, input.OldPassword, input.Email)
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // RESPUESTA EXITOSA
    response := data.Response{
        Ok: true,
        Data: "Correo de verificación enviado al email del usuario",
        StatusCode: http.StatusOK,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) deleteUser(w http.ResponseWriter, r *http.Request) {
    var input data.DeleterUserRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }

    // LÓGICA DE NEGOCIO
    err := app.user.DeleteUser(input.Email, input.Password)
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }
    // RESPUESTA EXITOSA
    response := data.Response{
        Ok: true,
        Data: "Usuario eliminado exitosamente",
        StatusCode: http.StatusOK,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) VerifyUpdateUser(w http.ResponseWriter, r *http.Request) {
    var input data.VerifyAccountUserRequestBody
    
    // MANEJO DE DECODIFICACIÓN (Usando auxiliar)
    if err := app.readJSON(w, r, &input); err != nil {
        app.errorResponse(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }
    // LÓGICA DE NEGOCIO
    err := app.user.VerifyUpdate(input.Email, input.Token)
    if err != nil {
        app.errorResponse(w, err.Error(), http.StatusInternalServerError)
        return
    }
    // RESPUESTA EXITOSA
    response := data.Response{
        Ok: true,
        Data: "Actualización verificada exitosamente se recomienda iniciar sesión de nuevo",
        StatusCode: http.StatusOK,
    }
    app.sendJsonResponse(&response, w)
}

func (app *application) errorResponse(w http.ResponseWriter, errorMsg string, status int) {
    // Creamos una instancia de tu estructura de respuesta de datos
    response := data.Response{
        Ok:          false,
        Error:       errorMsg,
        StatusCode:  status,
    }
    
    // Usamos tu método existente para enviar la respuesta JSON
    app.sendJsonResponse(&response, w)
}

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst interface{}) error {
    defer r.Body.Close() // CERRAR EL CUERPO DE LA PETICIÓN
    
    err := json.NewDecoder(r.Body).Decode(dst)
    if err != nil {
        app.errorLog.Println("Error al decodificar el cuerpo de la petición:", err)
    }
    return err
}