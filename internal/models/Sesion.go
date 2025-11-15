package models

import (
    "context"
    "crypto/sha256" // Necesario para hashToken
    "database/sql"
    "errors"        // Necesario para errores personalizados
    "time"
)

type SesionModel struct {
    DB *sql.DB
}

// INSERTA UN NUEVO TOKEN DE SESION A LA BDD
func (m *SesionModel) Insert(userID int64, token string) (bool, error) {
	hash := hashToken(Token)

	stmt := `CALL InsertSesion(?, ?)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.DB.ExecContext(ctx, stmt, hash, userID)
	return err
}

// ELIMINA LA SESION INICIADA POR TAL TOKEN
func (m *SesionModel) Delete(Token string) error {
	hash := hashToken(Token)

	stmt := `CALL DeleteSesion(?)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.DB.ExecContext(ctx, stmt, hash)
	return err
}

// ACTUALIZA EL TOKEN, RECOMENDADO DE FORMA CONSTANTE POR EL FRONTEND
func (m *SesionModel) UpdateToken(Token string) string, error{
	hash := hashToken(Token)

	stmt = `CALL UpdateToken(?)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.DB.ExecContext(ctx, stmt, hash)
	return token, err
}

func hashToken(token string) []byte {
    hash := sha256.Sum256([]byte(token))
    return hash[:]
}