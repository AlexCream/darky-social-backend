package models

import (
	"database/sql"
)

type Validation struct {
	DB * sql.DB
}

func (m *Validation) InsertToken(token string, userID int) error {
	stmt := `CALL InsertValidationToken(?,?)`
	_, err := m.DB.Exec(stmt, token, userID)
	return err
	DB * sql.DB
}

//func (m *Validation) SelectAdmin(token string) (bool, error) {
//    var isRealAdmin bool
//
//    query := `SELECT validAdminSesion(?)`
//
//    err := m.DB.QueryRow(token, userID).Scan(&isRealAdmin)
//
//    if err != nil {
//        return 0, err
//    }
//	
//    return isRealAdmin, nil
//}
//
//func (m *Validation) SelectUserID(token string) (int, error) {
//    var IdUsuario int
//
//    query := `SELECT userIDSesion(?)`
//
//    err := m.DB.QueryRow(token, userID).Scan(&IdUsuario)
//	
//    if err != nil {
//        return 0, err
//    }
//	
//    return IdUsuario, nil
//}
