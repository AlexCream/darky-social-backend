package models

import (
    "database/sql"
)

type ProfileModel struct {
    DB *sql.DB
}
// ESTA PENSADO QUE LOS PERFILES SE GENEREN EN EL MISMO PROCEDIMIENO EN EL QUE SE
// CREAN NUEVOS USUARIOS, EL PROCEDIMIENTO LLAMADO EN MODEL-USERS-INSERT ASI QUE 
// AQUI SOLO SE MANEJARAN ACTUALIZACIONES Y CONSULTAS

// Actualiza el nombre de usuario
func (m *ProfileModel) UpdateUsername(userID int, username string) error {
    stmt := `CALL UpdateName(?, ?)`
    _, err := m.DB.Exec(stmt, userID, username)
    return err
}


// Actualiza el nombre de usuario
func (m *ProfileModel) UpdateUsername(userID int, username string) error {
    stmt := `CALL UpdateName(?, ?)`
    _, err := m.DB.Exec(stmt, userID, username)
    return err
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
    stmt := `CALL ToggleNotification(?)`
    _, err := m.DB.Exec(stmt, userID)
    return err
}

// Cambia visibilidad pública
func (m *ProfileModel) ChangePublic(userID int, kind int) error {
    stmt := `CALL TogglePublic(?)`
    _, err := m.DB.Exec(stmt, userID, kind)
    return err
}

// Cambia modo de vista
func (m *ProfileModel) ChangeModeView(userID int) error {
    stmt := `CALL ToggleModeView(?)`
    _, err := m.DB.Exec(stmt, userID)
    return err
}

func (m *ProfileModel) GetProfile(idUsuarioConsulta, idPerfilConsultado int) error {
    stmt := `CALL GetProfile(?,?)`
    _, err := m.DB.Exec(stmt, idUsuarioConsulta, idPerfilConsultado)
    return err
}