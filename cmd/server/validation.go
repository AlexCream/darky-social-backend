package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"

	"darky.foxowdv.net/internal/data"
	"golang.org/x/crypto/argon2"
)

func (app *application) validateRegisterData(data *data.UserRegister) (bool, string, string, string, string) {
	email := strings.ReplaceAll(strings.TrimSpace(data.Email), " ", "")
	username := strings.ReplaceAll(strings.TrimSpace(data.Username), " ", "_")
	password := strings.TrimSpace(data.Password)
	passwordConfirm := strings.ReplaceAll(strings.TrimSpace(data.PasswordConfirm), " ", "")

	// Email
	if email == "" {
		return false, "", "", "", "Se requiere un correo"
	}

	if len(email) > 100 {
		return false, "", "", "", "El correo no puede ser mayor a 100 caracteres"
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return false, "", "", "", "El formato del correo electrónico no es válido"
	}

	// Username
	if username == "" {
		return false, "", "", "", "Se requiere un nombre de usuario"
	}

	if len(username) > 50 {
		return false, "", "", "", "El nombre de usuario no puede ser mayor a 50 caracteres"
	}

	if len(username) < 3 {
		return false, "", "", "", "El nombre de usuario debe de tener al menos 3 caracteres"
	}

	// Password
	if password == "" {
		return false, "", "", "", "Se requiere una contraseña"
	}

	if strings.ContainsAny(password, " ") {
		return false, "", "", "", "La contraseña no puede contener espacios en blanco"
	}

	if len(password) > 128 {
		return false, "", "", "", "La contraseña no puede ser mayor a 128 caracteres"
	}

	if len(password) < 8 {
		return false, "", "", "", "La contraseña debe de tener al menos 8 caracteres"
	}

	// Password confirmation
	if password != passwordConfirm {
		return false, "", "", "", "Las contraseñas no coinciden"
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return false, "", "", "", err.Error()
	}

	return true, email, hashedPassword, username, ""
}

func hashPassword(password string) (string, error) {
	// Generate a random salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// Argon2 parameters
	const (
		memory      = 64 * 1024 // 64 MB
		iterations  = 3
		parallelism = 2
		keyLength   = 32
	)

	// Generate hash
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	// Encode to base64 for storage
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// Format: $argon2id$v=19$m=65536,t=3,p=2$salt$hash
	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism, b64Salt, b64Hash)

	return encodedHash, nil

}
