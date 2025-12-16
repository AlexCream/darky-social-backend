package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"darky.foxowdv.net/internal/data"
	"github.com/julienschmidt/httprouter"
)

func (app *application) updateUserUsername(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	username := strings.TrimSpace(inData.Username)

	if username == "" {
		app.clientError(w, http.StatusBadRequest, "El nombre del usuario no puede estar vacío")
		return
	}

	if len(username) > 50 {
		app.clientError(w, http.StatusBadRequest, "El nombre de usuario no puede exceder 50 caracteres")
		return
	}

	status, err := app.profile.UpdateUsername(userID, username)

	if err != nil {
		if status == 1 {
			app.clientError(w, http.StatusConflict, err.Error())
		} else {
			app.serverError(w, err, "error interno del servidor")
		}
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Nombre modificado exitosamente a " + username,
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)

}

func (app *application) updateUserDescription(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	biography := strings.TrimSpace(inData.Biography)

	if len(biography) > 500 {
		app.clientError(w, http.StatusBadRequest, "La descripcion no puede exceder 500 caracteres")
		return
	}

	err = app.profile.UpdateBiography(userID, biography)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Biografia modificada correctamente",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserUsernameAndDescription(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var inData data.UserPatchRequestBody
	err = decoder.Decode(&inData)

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "debe enviarse un cuerpo JSON valido con \"description\" y \"username\"")
		return
	}

	username := strings.TrimSpace(inData.Username)
	biography := strings.TrimSpace(inData.Biography)

	if username == "" {
		app.clientError(w, http.StatusBadRequest, "El nombre del usuario no puede estar vacío")
		return
	}

	if len(username) < 5 {
		app.clientError(w, http.StatusBadRequest, "El nombre de usuario no puede ser menor a 5 caracteres")
		return
	}

	if len(username) > 50 {
		app.clientError(w, http.StatusBadRequest, "El nombre de usuario no puede exceder 50 caracteres")
		return
	}

	if len(biography) > 500 {
		app.clientError(w, http.StatusBadRequest, "La descripcion no puede exceder 500 caracteres")
		return
	}

	status, err := app.profile.UpdateUsername(userID, username)

	if err != nil {
		if status == 1 {
			app.clientError(w, http.StatusConflict, err.Error())
		} else {
			app.serverError(w, err, "error interno del servidor al actualizar el nombre de usuario")
		}
		return
	}

	err = app.profile.UpdateBiography(userID, biography)

	if err != nil {
		app.serverError(w, err, "error interno del servidor al actualizar la biografia")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Nombre modificado exitosamente a " + username + " y biografia actualizada",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)

}

func (app *application) updateUserPrivacy(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangePublic(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Estado de privacidad actualizado",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserModeview(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangeModeView(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Modo de vista actualizado",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	err = app.profile.ChangeNotification(userID)

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      strconv.Itoa(userID),
			Message: "Configuracion de notificaciones actualizada",
		},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) updateUserPhoto(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	// Limitar tamaño máximo (ej. 5MB)
	const maxFileSize = 5 << 20 // 5MB
	err = r.ParseMultipartForm(maxFileSize)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Error al leer el archivo")
		return
	}

	file, _, err := r.FormFile("photo")
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Campo 'photo' requerido")
		return
	}
	defer file.Close()

	// Leer los primeros bytes para detectar el tipo
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := http.DetectContentType(buf[:n])

	// Rewind el reader
	if seeker, ok := file.(interface {
		Seek(int64, int) (int64, error)
	}); ok {
		seeker.Seek(0, 0)
	}

	// Aceptar solo imágenes comunes
	var ext string
	switch contentType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		app.clientError(w, http.StatusBadRequest, "Tipo de archivo no soportado")
		return
	}

	// Crear directorio si no existe
	dir := "./uploads/users"
	if err := os.MkdirAll(dir, 0755); err != nil {
		app.serverError(w, err, "error al crear directorio de uploads")
		return
	}

	// Nombre de archivo: <userID>_<timestamp>.<ext>
	filename := fmt.Sprintf("%d_%d%s", userID, time.Now().Unix(), ext)
	dstPath := path.Join(dir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		app.serverError(w, err, "error al guardar el archivo")
		return
	}
	defer dst.Close()

	// Copiar contenido
	if _, err := io.Copy(dst, file); err != nil {
		app.serverError(w, err, "error al guardar el archivo")
		return
	}

	err = app.profile.UpdateProfilePicture(userID, dstPath)
	if err != nil {
		app.serverError(w, err, "error interno del servidor al actualizar la foto de perfil")
		return
	}

	// Responder con éxito y ruta relativa
	response := data.Response{
		Data: map[string]string{"path": dstPath},
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getUserProfileById(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.serverError(w, err, "error interno del servidor")
		return
	}

	if id == 0 {
		app.clientError(w, http.StatusBadRequest, "identificador de perfil incorrecto")
		return
	}

	profile, err := app.profile.GetProfileByUserId(id)

	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	id, err = validateSesion(app, r)
	if err != nil {
		app.serverError(w, err, "error al validar la sesion del usuario")
	}

	if id != 0 {
		profile.FollowedByMe, err = app.follower.UserFollowUser(id, profile.UserID)
		if err != nil {
			app.serverError(w, err, "error al obtener si un usuario sigue a otro")
		}
	} else {
		profile.FollowedByMe = false
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getUserProfileMe(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if id == 0 {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	if err != nil {
		app.serverError(w, err, "error al validar la sesion del usuario")
		return
	}

	profile, err := app.profile.GetProfileByUserId(id)

	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getUserProfileByUsername(w http.ResponseWriter, r *http.Request) {

	username := strings.TrimSpace(r.URL.Query().Get("username"))

	if len(username) < 3 {
		app.clientError(w, http.StatusBadRequest, "añada el parametro username de longitud minima 3")
		return
	}

	idprofile, err := app.profile.GetUserByUsername(username)

	if err != nil {
		app.serverError(w, err, "error al obtener el identificador del perfil del usuario")
		return
	}

	if idprofile == 0 {
		app.clientError(w, http.StatusNotFound, "este usuario no existe "+username)
		return
	}

	profile, err := app.profile.GetProfileByUserId(idprofile)

	if err != nil {
		app.serverError(w, err, err.Error())
		return
	}

	id, err := validateSesion(app, r)

	if err != nil {
		app.serverError(w, err, "error al validar la sesion del usuario")
	}

	if id != 0 {
		profile.FollowedByMe, err = app.follower.UserFollowUser(id, profile.UserID)
		if err != nil {
			app.serverError(w, err, "error al obtener si un usuario sigue a otro")
		}
	} else {
		profile.FollowedByMe = false
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) GetProfileMeConf(w http.ResponseWriter, r *http.Request) {
	userID, err := validateSesion(app, r)
	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	profile, err := app.profile.GetProfileMeConf(userID)

	if err != nil {
		app.serverError(w, err, "error al obtener la configuracion del perfil")
		return
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getUsersLikeUsername(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	username := strings.TrimSpace(r.URL.Query().Get("username"))

	if username == "" {
		app.clientError(w, http.StatusBadRequest, "no se proporciono un nombre de usuario para hacer la busqueda")
		return
	}

	profile, err := app.profile.GetProfilesByUsername(username, id)

	if err != nil {
		app.serverError(w, err, "error al hacer la busqueda de los usuarios")
		return
	}

	if len(profile) < 1 {
		app.clientError(w, http.StatusNotFound, "no existen usuarios con este nombre "+username)
		return
	}

	response := data.Response{
		Data: profile,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}
