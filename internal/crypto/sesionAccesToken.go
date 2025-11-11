package crypto // O el paquete donde decidas alojarla (ej: 'main' o 'util')

import (
	"errors"
	"time"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
)

// generateAccessToken crea un JWT de corta duración y lo firma.
// NOTA: Cambiamos la firma para devolver el token, la expiración (necesaria para la DB) y el error.
func GenerateUserToken(userID int64, jwtSecret []byte) (string, time.Time, error) { 
	// 1. DEFINIR UNA EXPIRACION DE VIDA (EJ: 30 minutos)
	expiry := time.Now().Add(30 * time.Minute)

	// 2. CREACION DEL MAPEO DE DATOS DENTRO DEL TOKEN (Claims)
	claims := jwt.MapClaims{ // Usamos MapClaims para la creación
		"user_id": userID,
		"exp": expiry.Unix(), // Expiración en formato UNIX timestamp (CRÍTICO)
		"iat": time.Now().Unix(),
	}

	// 3. CREACION Y FIRMA DEL TOKEN CON LA CLAVE SECRETA
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(jwtSecret) 
	
	if err != nil {
		return "", time.Time{}, fmt.Errorf("error al firmar el token de usuario: %w", err)
	}

	// 4. DEVOLUCION DEL TOKEN FIRMADO Y SU TIEMPO DE EXPIRACION
	return signedToken, expiry, nil
}

type UserTokenClaims struct {
	UserID int64 `json:"user_id"` // Debe coincidir con la clave en la función de generación
	jwt.RegisteredClaims // Incluye 'exp', 'iat', etc.
}

func ValidateAndExtractUserID(tokenString string, jwtSecret []byte) (int64, error) {
	// 1. Analizar y validar el token usando el struct de claims
	token, err := jwt.ParseWithClaims(tokenString, &UserTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		
		// 2. VERIFICACION DEL ALGORITMO DE FIRMA
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("algoritmo de firma inesperado")
		}
		// 3. DEVOLUCION DE LA CLAVE SECRETA para la verificación criptográfica
		return jwtSecret, nil 
	})

	if err != nil {
		// Captura errores de expiración, mala firma, o claims malformados
		return 0, err 
	}

	// 4. Verificar que el token sea válido (firma y tiempo de expiración)
	if !token.Valid {
		return 0, errors.New("token JWT inválido")
	}

	// 5. Extraer los claims y el userID
	// El token.Claims ahora es del tipo *UserTokenClaims
	claims, ok := token.Claims.(*UserTokenClaims)
	if !ok {
		return 0, errors.New("claims del token no válidos o faltantes")
	}
	
	// 6. Devolver el ID del usuario
	return claims.UserID, nil
}