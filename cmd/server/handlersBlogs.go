package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"

	"darky.foxowdv.net/internal/data"
)

// crear un blog
func (app *application) CrearNuevoBlog(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var newBlog data.NewBlog
	err = decoder.Decode(&newBlog)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Datos de entrada inválidos")
		return
	}

	datos := data.Blog{
		ID:          random24(),
		AuthorID:    id,
		Title:       newBlog.Title,
		Description: newBlog.Description,
		ContentBody: newBlog.ContentBody,
		Tags:        newBlog.Tags,
		State:       false,
		Metadata: data.BlogMetadata{
			Views:        0,
			TotalScore:   0,
			TotalReports: 0,
			Dates: data.BlogDates{
				PublishedAt: time.Now(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
		},
	}

	newblog, err := app.mongoClient.InsertNewBlog(datos)

	if newblog.Acknowledged {

		app.blog.InsertNewBlog(datos.ID, id)

		if err != nil {
			err = nil
			app.serverError(w, err, "Error al insertar el blog en la base de datos")
			_, err := app.mongoClient.RealDeleteBlog(datos.ID)

			if err != nil {
				app.serverError(w, err, "Error al eliminar el blog de MongoDB tras fallo en SQL")
			}
			return
		}

		response := data.Response{
			Data: data.Success{
				Id:      datos.ID,
				Message: "Blog creado exitosamente",
			},
		}
		app.sendJsonResponse(w, http.StatusCreated, &response)
	} else {
		app.serverError(w, err, "Error al crear el blog")
	}
}

func (app *application) ChangeBlogVisibility(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	succes, codigo, err := app.blog.ChangeBlogVisibility(idStr, userID)

	if !succes {
		app.serverError(w, err, "Error al cambiar la visibilidad del blog")
		return
	}

	if err != nil {
		app.clientError(w, codigo, "Error al cambiar la visibilidad del blog")
		return
	}
	response := data.Response{
		Data: data.Success{
			Id:      idStr,
			Message: "Visibilidad del blog cambiada exitosamente",
		},
	}
	app.sendJsonResponse(w, codigo, &response)
}

func (app *application) getBlog(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	status, err := app.blog.GetBlogStatusByID(idStr)

	if err != nil {
		if status {
			app.clientError(w, http.StatusNotFound, "El blog no existe")
			return
		} else {
			app.serverError(w, err, "Error al obtener el estado del blog")
			return
		}
	}

	if !status {
		app.clientError(w, http.StatusUnauthorized, "El blog no está publicado")
		return
	}

	var blog = data.Blog{}

	err = app.mongoClient.GetBlogByID(idStr, &blog)

	if err != nil {
		app.serverError(w, err, "Error al buscar el blog en mongoDB "+idStr)
		return
	}

	response := data.Response{
		Data: blog,
	}
	app.sendJsonResponse(w, http.StatusOK, &response)
}

// eliminar un blog
// modificar un blog
// listar borradores del usuario

// Manejadores para las reacciones a blogs
// reaccionar a un blog
// eliminar reaccion a un blog

// Manejadores para el sistema de contenido
// obtener feed de blogs
// obtener blogs para descubrir
// obtener blogs por tag
// buscar blogs
// Manejadores para los tags
// crear tag
// listar tags;
func random24() string {
	b := make([]byte, 18) // 18 bytes = 24 chars en base64 sin padding
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
