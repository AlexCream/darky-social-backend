package dataBody

type NewTagRequestBody struct {
	TagName     string `json:"name"`
	Description string `json:"description"`
	//IconImage   file   `json:"icon"`
	TokenSesion string `json:"TokenSesion"`
}
