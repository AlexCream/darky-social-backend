package models

import (
	"database/sql"
	"golang.org/x/crypto/bcrypt"

	//"darky.foxowdv.net/internal/data"
)

type UserModel struct {
	DB * sql.DB
}

func (m *UserModel) Insert(email, password, username string) (int, error) {

	// HASHEO DE LA CONTRASEÑA
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	
	if err != nil {
		return 0, err
	}

	// CREACION DEL STATEMENT
	stmt := `INSERT INTO users (email, hashed_password, username, date_register) VALUES(?, ?, ?, NOW())`

	// EJECUCION DEL QUERY
	result, err := m.DB.Exec(stmt, email, string(hashedPassword), username)

	if err != nil {
		// MANEJAR EL ERROR DE CLAVES UNICAS YA EXISTENTES (USERNAME O EMAIL)
		return 0, err
	}

	// OBTENCION DEL ID DE USUARIO
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

