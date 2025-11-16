package models

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	"darky.foxowdv.net/internal/data"
)

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) Register(user data.UserRegister) (string, error) {

	stmt := `CALL InserUser(?, ?, ?, NOW(), ?)`

	// Insertar usuario
	var id string
	err := m.DB.QueryRow(stmt, user.Email, user.Password, user.Username).Scan(&id)
	if err != nil {
		return "0", err
	}

	// OPCIONAL: Enviar correo de verificación
	/*
		err = email.SendVerificationEmail(email, token, id)
		if err != nil {
			return id, err
		}
	*/

	return id, nil
}

func (m *UserModel) CheckUsername(username string) (bool, error) {
	stmt := `SELECT IsUsernameUsed(?);`
	var exists bool
	err := m.DB.QueryRow(stmt, username).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (m *UserModel) CheckEmail(email string) (bool, error) {
	stmt := `SELECT IsEmailUsed(?);`
	var exists bool
	err := m.DB.QueryRow(stmt, email).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (m *UserModel) VerifyAccount(userID int, token string) error {

	stmt := `CALL VerifyAccount(?, ?, NOW())`

	_, err := m.DB.Exec(stmt, userID, token)
	return err
}

func (m *UserModel) UpdatePassword(userID int, newPassword string) error {

	stmt := `CALL UpdatePassword(?, ?, NOW())`

	_, err := m.DB.Exec(stmt, userID, newPassword)
	return err
}

func (m *UserModel) Delete(userID int) error {

	stmt := `CALL DeleteUser(?, NOW())`

	_, err := m.DB.Exec(stmt, userID)
	return err
}

func (m *UserModel) DeleteReal(userID int) error {

	stmt := `CALL RealDeleteUser(?)`

	_, err := m.DB.Exec(stmt, userID)
	return err
}

func CreateToken() string {
	bytes := make([]byte, 6)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
