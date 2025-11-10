package main

import (
	"net/http"
	"darky.foxowdv.net/internal/data"
	"darky.foxowdv.net/internal/models"
	"encoding/json"
)

func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
    // MANEJADOR POST para ingresar los datos de un usuario dentro de la base de datos
	// Recibe un body con los datos del usuario (email, password, username)
	var input data.RegisterRequest
	var response data.Response
	
	// DECODIFICAR EL CUERPO DE LA PETICIÓN JSON
	err := json.NewDecoder(r.Body).Decode(&input)

	// CERRAR EL CUERPO DE LA PETICIÓN
	defer r.Body.Close()

	// RESPUESTA DE ERROR SI FALLA LA DECODIFICACIÓN
	if err != nil {
		app.errorLog.Println("Error al decodificar el cuerpo de la petición:", err)
		response = data.Response{
			Ok:         false,
			Error:      "Solicitud inválida",
			StatusCode: http.StatusBadRequest,
		}
		app.sendJsonResponse(&response, w)
		return
	}

	// RESPUESTA DE ERROR SI EL EMAIL NO ES VÁLIDO
	if !models.IsValidEmailSimple(input.Email) {
		response = data.Response{
			Ok:         false,
			Error:      "Email inválido",
			StatusCode: http.StatusBadRequest,
		}
		app.sendJsonResponse(&response, w)
		return
	}

	// RESPUESTA DE ERROR SI FALTAN CAMPOS OBLIGATORIOS
	if input.Email == "" || input.Password == "" || input.Username == "" {
		response = data.Response{
			Ok:         false,
			Error:      "Campos obligatorios faltantes",
			StatusCode: http.StatusBadRequest,
		}
		app.sendJsonResponse(&response, w)
		return
	}
	

	response = data.Response{
		Ok:         true,
		Data:       map[string]interface{}{
            "username": input.Username, 
            "password": input.Password, 
            "email": input.Email,
        },
		Error:      "",
		StatusCode: http.StatusOK,
	}
	app.sendJsonResponse(&response, w)
	return
	// LLAMAR AL MODELO DE USUARIO PARA INSERTAR EL NUEVO USUARIO
	newUserID, err := app.user.Insert(input.Email, input.Password, input.Username) 

	// MANEJO DEL ERROR DE LA INSERSION
	if err != nil {
		response = data.Response{
			Ok:         false,
			Error:      err.Error(),
			StatusCode: http.StatusInternalServerError,
		}
		app.sendJsonResponse(&response, w)
		return
	}

    token, err := app.generateJWT(newUserID, input.Email) 

	// MANEJO DEL ERROR DE LA GENERACION DEL TOKEN PARA VALIDAR
	if err != nil {
		response = data.Response{
			Ok:         false,
			Error:      "Error al generar el token de validación",
			StatusCode: http.StatusInternalServerError,
		}
		app.sendJsonResponse(&response, w)
		return
	}

	// RESPUESTA EXITOSA
	response = data.Response{
		Ok:           true,
		Data:         map[string]interface{}{
            "user_id": newUserID, 
            "token": token, 
            "email": input.Email,
        },
		StatusCode:   http.StatusCreated, // CODIGO 201 IDEAL PARA LA CREACION DE UN RECURSO
	}

	app.sendJsonResponse(&response, w)
}

/*
func (app *application) verifyAccount(w http.ResponseWriter, r *http.Request) {
    // 1. Decodificar el JSON de la petición (email, password, etc.)
    // 2. Validar los datos de entrada
    // 3. Llamar al modelo de usuario para guardar el nuevo usuario en la DB
    // 4. Enviar una respuesta JSON de éxito o error
	
	// Por ahora, solo un esqueleto:
	app.infoLog.Println("Petición de registro de usuario recibida")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Usuario registrado (simulado)"))
}

func (app *application) updateUserEmail(w http.ResponseWriter, r *http.Request) {
    // 1. Decodificar el JSON de la petición (email, password, etc.)
    // 2. Validar los datos de entrada
    // 3. Llamar al modelo de usuario para guardar el nuevo usuario en la DB
    // 4. Enviar una respuesta JSON de éxito o error
	
	// Por ahora, solo un esqueleto:
	app.infoLog.Println("Petición de registro de usuario recibida")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Usuario registrado (simulado)"))
}

func (app *application) updateUserPassword(w http.ResponseWriter, r *http.Request) {
    // 1. Decodificar el JSON de la petición (email, password, etc.)
    // 2. Validar los datos de entrada
    // 3. Llamar al modelo de usuario para guardar el nuevo usuario en la DB
    // 4. Enviar una respuesta JSON de éxito o error
	
	// Por ahora, solo un esqueleto:
	app.infoLog.Println("Petición de registro de usuario recibida")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Usuario registrado (simulado)"))
}

func (app *application) deleteUser(w http.ResponseWriter, r *http.Request) {
    // 1. Decodificar el JSON de la petición (email, password, etc.)
    // 2. Validar los datos de entrada
    // 3. Llamar al modelo de usuario para guardar el nuevo usuario en la DB
    // 4. Enviar una respuesta JSON de éxito o error
	
	// Por ahora, solo un esqueleto:
	app.infoLog.Println("Petición de registro de usuario recibida")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Usuario registrado (simulado)"))
}
*/