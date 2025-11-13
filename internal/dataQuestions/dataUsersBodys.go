package dataBody

// BODY DE LAS SOLICITUDES POST
// User Registration
type RegisterUserRequestBody struct {
	Email		string	`json:"email"`
	Password	string	`json:"password"`
	Username	string	`json:"username"`
}

type VerifyAccountUserRequestBody struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

type DeleterUserRequestBody struct {
	Email		string	`json:"email"`
	Password	string	`json:"password"`
	TokenSesion string `json:"TokenSesion"`
}

type UpdateUserEmailRequestBody struct {
	OldEmail string `json:"old_email"`
	NewEmail string `json:"new_email"`
	TokenSesion string `json:"TokenSesion"`
}

type UpdateUserPasswordRequestBody struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
	TokenSesion string `json:"TokenSesion"`
}