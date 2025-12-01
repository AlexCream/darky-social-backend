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
	stmt := `CALL IsUsernameUsed(?)`
	var exists bool
	err := m.DB.QueryRow(stmt, username).Scan(&exists)

	if err != nil {
		return 0, err
	}

	if exists {
		return 1, fmt.Errorf("el nombre de usuario ya está en uso")
	}

	stmt = `CALL UpdateUsername(?, ?)`
	_, err = m.DB.Exec(stmt, userID, username)
	return 1, err
}

// Actualiza la biografía
func (m *ProfileModel) UpdateBiography(userID int, biography string) error {
	stmt := `CALL UpdateBiography(?, ?)`
	_, err := m.DB.Exec(stmt, userID, biography)
	return err
}

// Actualiza el nombre completo
func (m *ProfileModel) UpdateFullName(userID int, fullname string) error {
	stmt := `CALL UpdateFullName(?, ?)`
	_, err := m.DB.Exec(stmt, userID, fullname)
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

	scanErr := rows.Scan(
		&p.ID,
		&p.Username,
		&p.ProfilePicture,
		&p.FullName,
		&p.Biography,
	)

	if scanErr != nil {
		// eso significa que vino solo username y profilepicture (perfil privado)
		rows.Close()
		rows, err = m.DB.Query(stmt, userID) // volver a ejecutar
		if err != nil {
			return nil, err
		}

		rows.Next()
		scanErr = rows.Scan(
			&p.Username,
			&p.ProfilePicture,
		)

		if scanErr != nil {
			return nil, scanErr
		}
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

	scanErr := rows.Scan(
		&p.ID, &p.Username, &p.ProfilePicture, &p.FullName, &p.Biography,
	)

	if scanErr != nil {
		// This likely means it's a private profile with fewer columns.
		// We can check the number of columns to be sure.
		cols, _ := rows.Columns()
		if len(cols) == 2 {
			// Re-scan with the correct number of fields for a private profile.
			// We need to re-query as the result set is already partially consumed.
			row := m.DB.QueryRow(stmt, username)
			err = row.Scan(&p.Username, &p.ProfilePicture)
			if err != nil {
				return nil, err
			}
			return &p, nil
		}
		return nil, scanErr
	}

	return &p, nil
}
