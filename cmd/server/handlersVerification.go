package main

/*

func (app *application) verifyAccount(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesión no iniciada")
		return
	}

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
		Ok:         true,
		Data:       "Cuenta verificada exitosamente",
		StatusCode: http.StatusOK,
	}
	app.sendJsonResponse(&response, w)
}

func sendVerificationEmail() {

}
*/
