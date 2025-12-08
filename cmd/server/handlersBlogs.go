package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
	"go.mongodb.org/mongo-driver/bson/primitive"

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
		var createdID string

		// Intentar extraer el hex del ObjectID de forma robusta
		if oid, ok := newblog.InsertedID.(primitive.ObjectID); ok {
			createdID = oid.Hex()
		} else if str, ok := newblog.InsertedID.(string); ok {
			createdID = str
		} else {
			// Fallback: convertir a string y limpiar si contiene "ObjectID"
			raw := fmt.Sprint(newblog.InsertedID)
			// Si contiene ObjectID("..."), extraer solo el hex
			if len(raw) > 10 && raw[:9] == "ObjectID(" {
				// Extraer contenido entre comillas: ObjectID("692f15e52a558f4b82de4b0d")
				createdID = raw[10 : len(raw)-2] // salta ObjectID(" y quita ")
			} else {
				createdID = raw
			}
		}

		app.blog.InsertNewBlog(createdID, id)

		if err != nil {
			err = nil
			app.serverError(w, err, "Error al insertar el blog en la base de datos")
			_, err := app.mongoClient.RealDeleteBlog(createdID)

			if err != nil {
				app.serverError(w, err, "Error al eliminar el blog de MongoDB tras fallo en SQL")
			}
			return
		}

		response := data.Response{
			Data: data.Success{
				Id:      createdID,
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

// eliminar un blog
// modificar un blog
// listar borradores del usuario
// cambiar visibilidad del blog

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
