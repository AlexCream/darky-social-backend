package dataBody

// BODY DE LAS SOLICITUDES POST
// User Registration
type RegisterUserRequestBody struct {
	Email		string	`json:"email"`
	Password	string	`json:"password"`
	Username	string	`json:"username"`
}

// TOKEN PARA VALIDAR UNA CUENTA 
// (TANTO POR CAMBIO DE CONTRASEÑA COMO POR CREADA POR PRIMERA VEZ)
type VerifyAccountUserRequestBody struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

// ENDPOINT BODY PARA HACER LA ACTUALIZACION DE UNA CONTRASEÑA
type UpdateUserPasswordRequestBody struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
	TokenSesion string `json:"TokenSesion"`
}