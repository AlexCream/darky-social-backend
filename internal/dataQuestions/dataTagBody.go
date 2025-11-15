package dataBody

type NewTagRequestBody struct {
	TagName String `json:"name"`
	Description String `json:"description"`
	IconImage File `json:"icon"`
	TokenSesion string `json:"TokenSesion"`
}