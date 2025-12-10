package models

import (
	"database/sql"
	"fmt"

	"darky.foxowdv.net/internal/data"
)

type ProfileModel struct {
	DB *sql.DB
}

// ESTA PENSADO QUE LOS PERFILES SE GENEREN EN EL MISMO PROCEDIMIENO EN EL QUE SE
// CREAN NUEVOS USUARIOS, EL PROCEDIMIENTO LLAMADO EN MODEL-USERS-INSERT ASI QUE
// AQUI SOLO SE MANEJARAN ACTUALIZACIONES Y CONSULTAS

// Actualiza el nombre de usuario
func (m *ProfileModel) UpdateUsername(userID int, username string) (int, error) {
	stmt := `SELECT GetUsernameOf(?)`
	var myUsername string
	err := m.DB.QueryRow(stmt, userID).Scan(&myUsername)

	if err != nil {
		return 0, err
	}

	if myUsername != username {
		stmt = `CALL IsUsernameUsed(?)`
		var exists bool
		err = m.DB.QueryRow(stmt, username).Scan(&exists)
		if err != nil {
			return 0, err
		}

		if exists {
			return 1, fmt.Errorf("el nombre de usuario ya está en uso")
		}
		stmt = `CALL UpdateUsername(?, ?)`
		_, err = m.DB.Exec(stmt, userID, username)
	}
	return 1, err
}

// Actualiza la biografía
func (m *ProfileModel) UpdateBiography(userID int, biography string) error {
	stmt := `CALL UpdateBiography(?, ?)`
	_, err := m.DB.Exec(stmt, userID, biography)
	return err
}

// Cambia el estado de notificaciones
func (m *ProfileModel) ChangeNotification(userID int) error {
	stmt := `CALL UpdateNotifications(?)`
	_, err := m.DB.Exec(stmt, userID)
	return err
}

// Cambia visibilidad pública
func (m *ProfileModel) ChangePublic(userID int) error {
	stmt := `CALL UpdatePublic(?)`
	_, err := m.DB.Exec(stmt, userID)
	return err
}

// Cambia modo de vista
func (m *ProfileModel) ChangeModeView(userID int) error {
	stmt := `CALL UpdateModeview(?)`
	_, err := m.DB.Exec(stmt, userID)
	return err
}

func (m *ProfileModel) GetProfileByUserId(userID int) (*data.Profile, error) {
	stmt := `CALL GetProfile(?)`

	rows, err := m.DB.Query(stmt, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		// no existe el usuario o no hay perfil
		return nil, fmt.Errorf("usuario no encontrado")
	}

	var p data.Profile

	err = rows.Scan(
		&p.UserID,
		&p.Username,
		&p.ProfilePicture,
		&p.Followers,
		&p.Rating,
		&p.Biography,
		&p.Email,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (m *ProfileModel) GetUserByUsername(username string) (*data.Profile, error) {
	stmt := `CALL GetProfileByUsername(?)`

	rows, err := m.DB.Query(stmt, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		// no existe el usuario o no hay perfil
		return nil, fmt.Errorf("usuario no encontrado")
	}

	var p data.Profile

	err = rows.Scan(
		&p.UserID,
		&p.Username,
		&p.ProfilePicture,
		&p.Followers,
		&p.Rating,
		&p.Biography,
		&p.Email,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (m *ProfileModel) GetUsernameById(userID int) (string, error) {
	stmt := `SELECT GetUsernameOf(?)`

	var username string // Declare username here
	err := m.DB.QueryRow(stmt, userID).Scan(&username)
	if err != nil {
		return "", err
	}
	return username, nil
}
