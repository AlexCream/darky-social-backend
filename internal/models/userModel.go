package models

import (
	"database/sql"
	"darky.foxowdv.net/internal/email"
)

type UserModel struct {
	DB * sql.DB
}

func (m *UserModel) InsertRegister(email, password, username string) (error) {
	
	// CREACION DEL STATEMENT PARA LA TABLA TEMPORAL
	stmt := `INSERT INTO registers (email, pass_hash, username, date, token) VALUES(?, ?, ?, NOW(),?)`

	token := CreateToken()

	// EJECUCION DEL QUERY
	result, err := m.DB.Exec(stmt, email, password, username, token)
	if err != nil {
		return err
	}

	// OBTENCION DEL ID DE USUARIO
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// ENVIO DEL CORREO PARA LA VALIDACION
	err = email.SendVerificationEmail(email, token, 1)
	if err != nil {
		return err
	}

	return nil
}

func (m *UserModel) SelectRegister(email, token string) int, string, string, error {
	var registredUserID
	var username
	var pass_hash

	stmtSelect := `SELECT id, username, pass_hash FROM registers WHERE email = ? AND token = ?`
    
	err = m.DB.QueryRow(stmtSelect, email, token).Scan(&registredUserID, &username, &pass_hash) 
    
	if err != nil {
        if err == sql.ErrNoRows {
            return 0, "", "", errors.New("Invalid email or token")
        }
        return 0, "", "", err
    }

	return registredUserID, username, pass_hash, nil
}

func (m *UserModel) VerifyAccount(registredUserID int, username, pass_hash, email string) error {
	// Comienzo de una transaccion
    tx, err := m.DB.Begin()
    if err != nil {
        return err
    }
    // El defer asegura que la transacción se revierta si hay un error.
    // Si Commit se ejecuta más adelante, Rollback no tendrá efecto.
    defer tx.Rollback() 

    // Insersion del usuario registrado en la tabla de usuarios oficial
    stmtInsertUser := `INSERT INTO users (email, pass_hash, date_register) VALUES(?, ?, NOW())`
    resultUser, err := tx.Exec(stmtInsertUser, email, pass_hash)
    if err != nil {
        return err // El defer Rollback() se encargará de revertir
    }

	// Obtencion del ID del nuevo usuario insertado
    userID, err := resultUser.LastInsertId()
    if err != nil {
        return err
    }

    // Insercion de la entrada del usuario en perfiles
    stmtInsertProfile := `INSERT INTO profiles (username) VALUES(?,?)`
    resultProfile, err := tx.Exec(stmtInsertProfile, username)
    if err != nil {
        return err // El defer Rollback() se encargará de revertir
    }

	// Obtencion del ID del perfil insertado
    profileID, err := resultProfile.LastInsertId()
    if err != nil {
        return err
    }

    // Creacion de la relacion usuario - perfil
    stmtInsertJoin := `INSERT INTO user_profile (user_id, profile_id) VALUES(?, ?)`
    _, err = tx.Exec(stmtInsertJoin, userID, profileID)
    if err != nil {
        return err // El defer Rollback() se encargará de revertir
    }

    // Eliminacion del registro temporal de registers
    stmtDelete := `DELETE FROM registers WHERE id = ?`
    _, err = tx.Exec(stmtDelete, registredUserID)
    if err != nil {
        return err // El defer Rollback() se encargará de revertir
    }

    // Si llegamos hasta aquí, todo fue exitoso. Confirmamos la transacción.
    err = tx.Commit()
    if err != nil {
        return err // Error al confirmar, aunque raro es posible
    }

    return nil
}

func (m *UserModel) GetUserByID(userID int){

}

func (m *UserModel) GetUserByID(userID int){
	
}

func (m *UserModel) UpdateEmail(newEmail, oldEmail, passwordhash string) error {
	// Verificar la contraseña actual del usuario
	var userID string
	var storedHash string
	stmt := `SELECT id, pass_hash FROM users WHERE email = ?`
	err := m.DB.QueryRow(stmt, oldEmail).Scan(&userID, &storedHash)

	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("Usuario no encontrado")
		}
		return err
	}

	// Comparar la contraseña proporcionada con el hash almacenado
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(passwordhash))
	if err != nil {
		return errors.New("Credenciales inválidas")
	}
	
	token := CreateToken()

	// Actualizar el email en la tabla provisional de la base de datos y 
	// generar un token de verificación
	insertStatement:= `INSERT INTO users_changes (user_id, new_email, new_password, token, date) VALUES(?, ?, ?, ?, NOW())`
	_, err = m.DB.Exec(insertStatement, userID, newEmail, passwordhash, token)
	if err != nil {
		return err
	}

	err = email.SendVerificationEmail(newEmail, token, 2)
	if err != nil {
		return err
	}
	return nil
}

func (m *UserModel) UpdatePass(NewPassword, OldPassword, email string) error {
	// Verificar la contraseña actual del usuario
	var userID string
	var storedHash string
	stmt := `SELECT id, pass_hash FROM users WHERE email = ?`
	err := m.DB.QueryRow(stmt, email).Scan(&userID, &storedHash)

	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("Usuario no encontrado")
		}
		return err
	}

	// Comparar la contraseña proporcionada con el hash almacenado
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(OldPassword))
	if err != nil {
		return errors.New("Credenciales inválidas")
	}
	
	token := CreateToken()

	// Actualizar el email en la tabla provisional de la base de datos y 
	// generar un token de verificación
	insertStatement:= `INSERT INTO users_changes (user_id, new_email, new_password, token, date) VALUES(?, ?, ?, ?, NOW())`
	_, err = m.DB.Exec(insertStatement, userID, email, NewPassword, token)
	if err != nil {
		return err
	}

	// Enviar correo de verificación para cambio de contraseña
	err = email.SendVerificationEmail(email, token, 3)
	if err != nil {
		return err
	}
	return nil
}

func (m *UserModel) VerifyUpdate(email, token string) error {
	// Comienzo de una transaccion
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}
	// El defer asegura que la transacción se revierta si hay un error.
	// Si Commit se ejecuta más adelante, Rollback no tendrá efecto.
	defer tx.Rollback()

	var userID int
	var newEmail string
	var newPassword string

	// Obtener el registro correspondiente al email y token
	stmtSelect := `SELECT user_id, new_email, new_password FROM users_changes WHERE new_email = ? AND token = ?`
	err = tx.QueryRow(stmtSelect, email, token).Scan(&userID, &newEmail, &newPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			// No Rows es un error esperado, no es necesario hacer Rollback explícito ya que está en el defer
			return errors.New("Invalid email or token")
		}
		return err // El defer Rollback() se encargará de revertir
	}

	// Actualizar el email y/o contraseña en la tabla de usuarios oficial
	if newEmail != "" || newPassword != "" {
		if newEmail != "" {
			stmtUpdateEmail := `UPDATE users SET email = ?, pass_hash = ? WHERE id = ?`
			_, err = tx.Exec(stmtUpdateEmail, newEmail, newPassword, userID)
			if err != nil {
				return err // El defer Rollback() se encargará de revertir
			}
		}
	}
	// Eliminacion del registro temporal de users_changes
	stmtDelete := `DELETE FROM users_changes WHERE user_id = ?`
	_, err = tx.Exec(stmtDelete, userID)
	if err != nil {
		return err // El defer Rollback() se encargará de revertir
	}
	// Si llegamos hasta aquí, todo fue exitoso. Confirmamos la transacción.
	err = tx.Commit()
	if err != nil {
		return err // Error al confirmar, aunque raro es posible
	}
	return nil
}

func (m *UserModel) DeleteUser(id int, token string) error {
	// Verificar la contraseña actual del usuario
	var userID int
	var sessionID int

	stmt := `SELECT id, user_id FROM sessions WHERE tokenHash  = ?`
	err := m.DB.QueryRow(stmt, token).Scan(&sessionID, &userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("Token de sesion invalido")
		}
		return err
	}

	if userID != id {
		return errors.New("Usuario no correspondido")
	}

	// Eliminar el usuario de la base de datos
	deleteStmt := `
	DELETE FROM sessions WHERE  = false WHERE id = ?;
	UPDATE users SET status = false WHERE id = ?`
	
	_, err = m.DB.Exec(deleteStmt,sessionID, userID)
	if err != nil {
		return err
	}
	return nil
}