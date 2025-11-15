package main

import(
//	"net/http"
//	"darky.foxowdv.net/internal/data"
)

//func (app *application) createTag(w http.ResponseWriter, r *http.Request) {
//    // Limite de tamaño opcional (por seguridad)
//    r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB
//
//    // Necesario para leer multipart/form-data (esto me lo ayudo chatghpt)
//    err := r.ParseMultipartForm(10 << 20)
//    if err != nil {
//		app.errorResponse(w, "Error procesando formulario", http.StatusBadRequest)
//        return
//    }
//
//    // VALIDACION DE LOS CAMPOS DE TEXTO
//    tagName := r.FormValue("name")
//    description := r.FormValue("description")
//    token := r.FormValue("TokenSesion")
//
//	isAdmin, err := SelectAdmin(token)
//
//	if err != nil {
//		app.errorResponse(w, "Error verificando permisos del token", http.StatusInternalServerError)
//		return
//	}
//
//	if !isAdmin {
//		app.errorResponse(w, "Acceso no autorizado", http.StatusForbidden)
//		return
//	}
//
//    if tagName == "" {
//		app.errorResponse(w, "El nombre del tag es obligatorio", http.StatusBadRequest)
//        return
//    }
//
//    // OBTENCION DEL ARCHIVO ICONO
//    file, header, err := r.FormFile("icon")
//    if err != nil {
//		app.errorResponse(w, "Debes enviar un icono en 'icon'", http.StatusBadRequest)
//        return
//    }
//    defer file.Close()
//
//    // RUTA DONDE SE ASIGNARA EL GUARDADO DE ICONOS
//    savePath := "./uploads/tagIcons/" + header.Filename
//
//    // SE CREA EL ARCHIVO
//    out, err := os.Create(savePath)
//    if err != nil {
//		app.errorResponse(w, "No se pudo guardar la imagen", http.StatusInternalServerError)
//        return
//    }
//    defer out.Close()
//
//    // SE INSERTA EL CONTENIDO EN EL ARHCIVO
//    _, err = io.Copy(out, file)
//    if err != nil {
//		app.errorResponse(w, "Error guardando el icono", http.StatusInternalServerError)
//        return
//    }
//
//    // Aquí ya puedes insertar en BDD
//    tagID, err := app.models.Tags.Insert(tagName, description, savePath)
//
//	if err != nil {
//		app.errorResponse(w, "Error al añadir el tag a la BDD", http.StatusInternalServerError)
//        return
//	}
//
//    // Respuesta
//    response := data.Response{}
//
//	response.Ok = true;
//	response.Data = map[string]interface{}{
//    	"tagID": tagID,
//	}
//	response.StatusCode = http.StatusOK
//	app.sendJsonResponse(&response, w)
//}
//
//
///*
//router.Handler(http.MethodGet, "/api/admin/tags", dynamic.ThenFunc(app.listTags))
//router.Handler(http.MethodGet, "/api/admin/tags/:id", dynamic.ThenFunc(app.getTag))
//router.Handler(http.MethodPatch, "/api/admin/tags/:id/description", dynamic.ThenFunc(app.updateTagDescription))
//router.Handler(http.MethodPatch, "/api/admin/tags/:id/icon", dynamic.ThenFunc(app.updateTagIcon))
//router.Handler(http.MethodDelete, "/api/admin/tags/:id", dynamic.ThenFunc(app.deleteTag))
//*/
