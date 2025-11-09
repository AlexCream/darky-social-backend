package main

import (
	"net/http"
//	"github.com/julienschmidt/httprouter"
//	"github.com/justinas/alice"
)

func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
    // 1. Decodificar el JSON de la petición (email, password, etc.)
    // 2. Validar los datos de entrada
    // 3. Llamar al modelo de usuario para guardar el nuevo usuario en la DB
    // 4. Enviar una respuesta JSON de éxito o error
	
	// Por ahora, solo un esqueleto:
	app.infoLog.Println("Petición de registro de usuario recibida")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Usuario registrado (simulado)"))
}

//	router.Handler(http.MethodPost, "/api/auth/verify-email", dynamic.ThenFunc(app.verifyEmail))
//	router.Handler(http.MethodPatch, "/api/users/me/email", dynamic.ThenFunc(app.updateUserEmail))
//	router.Handler(http.MethodPatch, "/api/users/me/password", dynamic.ThenFunc(app.updateUserPassword))
//	router.Handler(http.MethodDelete, "/api/users/me",dynamic.ThenFunc(app.deleteUser))