package models

import (
	"database/sql"
)

var db *sql.DB

func SetDB(database *sql.DB) {
	db = database
}

// Actualiza el nombre de usuario
func UpdateUsername(id int, username string) error {
	stmt := `UPDATE profiles SET username = ? WHERE id = ?`
	_, err := db.Exec(stmt, username, id)
	return err
}

// Actualiza la biografía
func UpdateBiography(id int, biography string) error {
	stmt := `UPDATE profiles SET biography = ? WHERE id = ?`
	_, err := db.Exec(stmt, biography, id)
	return err
}

// Actualiza el nombre completo
func UpdateFullName(id int, fullname string) error {
	stmt := `UPDATE profiles SET fullname = ? WHERE id = ?`
	_, err := db.Exec(stmt, fullname, id)
	return err
}

// Cambia el estado de notificaciones (true <-> false)
func ChangeNotification(id int) error {
	stmt := `UPDATE profiles SET notification = NOT notification WHERE id = ?`
	_, err := db.Exec(stmt, id)
	return err
}

// Cambia el estado de visibilidad pública (true <-> false)
func ChangePublic(id int) error {
	stmt := `UPDATE profiles SET public = NOT public WHERE id = ?`
	_, err := db.Exec(stmt, id)
	return err
}

// Cambia el modo de vista (true <-> false)
func ChangeModeview(id int) error {
	stmt := `UPDATE profiles SET modeview = NOT modeview WHERE id = ?`
	_, err := db.Exec(stmt, id)
	return err
}
