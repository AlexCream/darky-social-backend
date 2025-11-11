package models

import (
    "context"
    "crypto/sha256" // Necesario para hashToken
    "database/sql"
    "errors"        // Necesario para errores personalizados
    "time"
)

type TokenModel struct {
    DB *sql.DB
}

func hashToken(token string) []byte {
    // Implementación usando SHA-256
    hash := sha256.Sum256([]byte(token))
    return hash[:]
}

// Exists verifica si el token proporcionado (por el cliente)
// existe en la DB y aún no ha expirado.
func (m *TokenModel) Exists(userID int64, token string) (bool, error) {
    hash := hashToken(token)

    // Consulta para verificar la existencia del hash para ese usuario Y si no ha expirado
    stmt := `SELECT COUNT(id) FROM sessions WHERE user_id = ? AND token_hash = ? AND expiry > NOW()`

    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()

    var count int

    // Usar QueryRow para obtener la cuenta
    err := m.DB.QueryRowContext(ctx, stmt, userID, hash).Scan(&count)
    if err != nil {
        return false, err
    }
    
    // Si count es 1, el token existe y es válido.
    return count == 1, nil 
}

// Rotate elimina el token viejo e inserta el nuevo en una sola transacción atómica.
func (m *TokenModel) Rotate(userID int64, oldToken, newToken string, expiry time.Time) error {
	// 1. Iniciar Transacción
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 2. Hashear ambos tokens
	oldHash := hashToken(oldToken)
	newHash := hashToken(newToken)

	// 3. Eliminar el token viejo
	stmtDelete := `DELETE FROM sessions WHERE user_id = ? AND token_hash = ?`
	result, err := tx.Exec(stmtDelete, userID, oldHash)
	if err != nil {
		return err
	}
    
    // Opcional: Verificar que se eliminó exactamente 1 fila (para detectar tokens duplicados o inválidos)
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        // Si no se eliminó nada, el token viejo era inválido o ya expiró.
        // Podrías decidir qué hacer aquí (ej: devolver un error específico)
        return sql.ErrNoRows // Usamos sql.ErrNoRows para indicar que no se encontró el token.
    }

	// 4. Insertar el token nuevo
	stmtInsert := `INSERT INTO sessions (user_id, token_hash, expiry, created_at) VALUES (?, ?, ?, NOW())`
	_, err = tx.Exec(stmtInsert, userID, newHash, expiry)
	if err != nil {
		return err // El defer Rollback() se ejecuta aquí
	}

	// 5. Confirmar la transacción
	return tx.Commit()
}

// DeleteByToken revoca un Refresh Token específico (usado para el Logout).
func (m *TokenModel) DeleteByToken(userID int64, token string) error {
	hash := hashToken(token)

	stmt := `DELETE FROM sessions WHERE user_id = ? AND token_hash = ?`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.DB.ExecContext(ctx, stmt, userID, hash)
	return err
}

func (m *TokenModel) GetNewSesionToken(Email, Password string) string, error{
	var userID

	stmt := `SELECT id FROM users WHERE email = ? AND pass_hash = ?`

	err := m.DB.QueryRow(stmt, Email, Password).Scan(&userID)

	if err != nil {
		return "", err
	}

	return generateAccessToken(UserId)
}



func (m *TokenModel) InsertNewToken(Token string) string, error{
	
	stmt = `INSERT INTO sessions (user_id, token_hash, expiry, created)
             VALUES (?, ?, ?, NOW())`

	// Usamos un contexto con timeout para consultas que no son transacciones.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.DB.ExecContext(ctx, stmt, userID, hash, expiry)
	return token, err
}