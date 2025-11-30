package models

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"darky.foxowdv.net/internal/data"
)

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) Register(user data.UserRegister) (string, error) {

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return "0", err
	}

	stmt := `CALL InsertUser(?, ?, ?)`

	// Insertar usuario
	var id string
	err = m.DB.QueryRow(stmt, user.Email, hashedPassword, user.Username).Scan(&id)
	if err != nil {
		return "0", err
	}

	return id, nil
}

func (m *UserModel) Login(user data.UserLogin) (bool, int, error) {
	stmt := `CALL GetUserPassword(?)`
	var password string
	var id int
	err := m.DB.QueryRow(stmt, user.Email).Scan(&id, &password)
	if err != nil {
		return false, 0, err
	}

	result, err := verifyPassword(user.Password, password)
	if err != nil {
		return false, 0, err
	}

	if !result {
		return false, 0, nil
	}

	return true, id, nil
}

func (m *UserModel) CheckUsername(username string) (bool, error) {
	stmt := `CALL IsUsernameUsed(?);`
	var exists bool
	err := m.DB.QueryRow(stmt, username).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (m *UserModel) CheckEmail(email string) (bool, error) {
	stmt := `CALL IsEmailUsed(?);`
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

func (m *UserModel) GetAdminStatus(userID int) (bool, error) {
	var isAdmin bool

	stmt := `SELECT IsAdmin(?)`

	err := m.DB.QueryRow(stmt, userID).Scan(&isAdmin)

	if err != nil {
		return false, fmt.Errorf("error interno de la base de datos")
	}

	return isAdmin, nil
}

func CreateToken() string {
	bytes := make([]byte, 6)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// Hash password using Argon2id
func hashPassword(password string) (string, error) {
	// Generate a random salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// Argon2 parameters
	const (
		memory      = 64 * 1024 // 64 MB
		iterations  = 3
		parallelism = 2
		keyLength   = 32
	)

	// Generate hash
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	// Encode to base64 for storage
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// Format: $argon2id$v=19$m=65536,t=3,p=2$salt$hash
	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism, b64Salt, b64Hash)

	return encodedHash, nil

}

func verifyPassword(password, encodedHash string) (bool, error) {
	// Extract salt and hash from the encoded string
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid hash format")
	}

	// Parse parameters from parts[3]: "m=65536,t=3,p=2"
	var memory, iterations uint32
	var parallelism uint8

	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism)
	if err != nil {
		return false, fmt.Errorf("failed to parse parameters: %w", err)
	}

	// Decode salt and hash
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("failed to decode salt: %w", err)
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	// Generate hash with same parameters
	comparisonHash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(hash)))

	return subtle.ConstantTimeCompare(hash, comparisonHash) == 1, nil
}
