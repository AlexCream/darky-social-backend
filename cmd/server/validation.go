package main

import (
	"regexp"
	"strings"

	"darky.foxowdv.net/internal/data"
)

func (app *application) validateRegisterData(data *data.UserRegister) ( bool, string ) {

	// Email
	if strings.TrimSpace(data.Email) == "" {
		return false, "Se requiere un correo"
	}

	if len(data.Email) > 100 {
		return false, "El correo no puede ser mayor a 100 caracteres"
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(data.Email) {
		return false, "El formato del correo electrónico no es válido"
	}


	// Username
	if strings.TrimSpace(data.Username) == "" {
		return false, "Se requiere un nombre de usuario"
	}

	if len(data.Username) > 50 {
		return false, "El nombre de usuario no puede ser mayor a 50 caracteres"
	}

	if len(data.Username) < 3 {
		return false, "El nombre de usuario debe de tener al menos 3 caracteres"
	}


	// Password
	if strings.TrimSpace(data.Password) == "" {
		return false, "Se requiere una contraseña"
	}

	if len(data.Password) > 128 {
		return false, "La contraseña no puede ser mayor a 128 caracteres"
	}

	if len(data.Password) < 8 {
		return false, "La debe de tener al menos 8 caracteres"
	}

	return true, ""
}
