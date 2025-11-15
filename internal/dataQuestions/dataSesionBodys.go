package dataBody

// BODY DE LA PETICION PARA INICIAR SESION
type LoginRequestBody struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}