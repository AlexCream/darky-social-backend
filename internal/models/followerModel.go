package procedures

// Actualiza el nombre de usuario
func InsertFollow(idFollows int, idFollowed int) error {
	stmt := `INSERT INTO followers (user_id_follows, user_id_followed) VALUES (?,?)`
	_, err := db.Exec(stmt, idFollows, idFollowed)
	return err
}

func DeleteFollow(idFollows int, idFollowed int) error {
	stmt := `DELETE FROM followers WHERE user_id_follows = ? AND user_id_followed = ?`
	_, err := db.Exec(stmt, idFollows, idFollowed)
	return err
}
func GetFollowersCountOf(id int) int{
	var followersCount
	stmt := `SEL`
}
// Actualiza la biografía
func GetFollowersOF(id int, biography string) error {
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
