package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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

	if len(newBlog.Title) < 5 {
		app.clientError(w, http.StatusBadRequest, "El titulo no puede ser menor a 5 caracteres")
		return
	}

	// Process tags: insert if new, get ID and name for all
	processedTags := make([]string, 0, len(newBlog.Tags))
	tagIDList := make([]int, 0, len(newBlog.Tags))
	for _, tag := range newBlog.Tags {
		tagID, tagName, err := app.tags.Insert(tag) // Insert returns ID and cleaned tagName
		if err != nil {
			// Log the error but continue processing other tags, or return an error if tag insertion is critical
			app.errorLog.Printf("Error inserting or getting tag '%s': %v", tag, err)
			// Optionally, you could skip this tag or return an error to the client
			continue
		}
		tagIDList = append(tagIDList, tagID)
		processedTags = append(processedTags, tagName)
	}
	newBlog.Tags = processedTags // Update the blog's tags with the cleaned/processed names

	datos := data.Blog{
		ID:          random24(),
		AuthorID:    id,
		Title:       newBlog.Title,
		Description: newBlog.Description,
		ContentBody: newBlog.ContentBody,
		Tags:        newBlog.Tags,
		State:       true,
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

		app.blog.InsertNewBlog(datos.ID, id, tagIDList)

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

func (app *application) CrearNuevoDraft(w http.ResponseWriter, r *http.Request) {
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

	if len(newBlog.Title) < 5 {
		app.clientError(w, http.StatusBadRequest, "El titulo no puede ser menor a 5 caracteres")
		return
	}

	// Process tags: insert if new, get ID and name for all
	processedTags := make([]string, 0, len(newBlog.Tags))
	tagIDList := make([]int, 0, len(newBlog.Tags))
	for _, tag := range newBlog.Tags {
		tagID, tagName, err := app.tags.Insert(tag) // Insert returns ID and cleaned tagName
		if err != nil {
			// Log the error but continue processing other tags, or return an error if tag insertion is critical
			app.errorLog.Printf("Error inserting or getting tag '%s': %v", tag, err)
			// Optionally, you could skip this tag or return an error to the client
			continue
		}
		tagIDList = append(tagIDList, tagID)
		processedTags = append(processedTags, tagName)
	}
	newBlog.Tags = processedTags // Update the blog's tags with the cleaned/processed names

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

		app.blog.InsertNewDraft(datos.ID, id, tagIDList)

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
				Message: "Borrador creado exitosamente",
			},
		}
		app.sendJsonResponse(w, http.StatusCreated, &response)
	} else {
		app.serverError(w, err, "Error al crear el blog")
	}
}

func (app *application) ChangeBlogVisibility(w http.ResponseWriter, r *http.Request) {

	userID, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	succes, codigo, err := app.blog.ChangeBlogVisibility(idStr, userID)

	if !succes {
		app.serverError(w, err, "Error al cambiar la visibilidad del blog")
		return
	}

	if err != nil {
		app.clientError(w, codigo, "Error al cambiar la visibilidad del blog")
		return
	}

	status, _ := app.blog.GetBlogStatusByID(idStr)

	err = app.mongoClient.SetBlogStatus(status, idStr)

	if err != nil {
		app.serverError(w, err, "Error al actualizar el status del blog en nosql")
		return
	}

	response := data.Response{
		Data: data.Success{
			Id:      idStr,
			Message: "Visibilidad del blog cambiada exitosamente a " + strconv.FormatBool(status),
		},
	}
	app.sendJsonResponse(w, codigo, &response)
}

func (app *application) getBlog(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	idStr := p.ByName("id")

	status, err := app.blog.GetBlogStatusByID(idStr)

	if err != nil {
		app.clientError(w, http.StatusNotFound, "El blog no existe")
		return
	}

	id, err := validateSesion(app, r)
	if !status {
		if err != nil {
			app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
			return
		}
		creator, err := app.blog.IsAuthorOf(id, idStr)
		if !creator {
			app.clientError(w, http.StatusUnauthorized, "El blog no está publicado")
			return
		}
		if err != nil {
			app.serverError(w, err, "error al validar si es el autor de el blog")
			return
		}
	}

	var blog = data.Blog{}

	err = app.mongoClient.GetBlogByID(idStr, &blog)

	if err != nil {
		app.serverError(w, err, "Error al buscar el blog en mongoDB "+idStr)
		return
	}

	blog.Reaction, _ = app.blog.GetMyReactionsTo(blog.ID, id)

	blog.Metadata.TotalScore, _ = app.blog.GetBlogScore(blog.ID)

	response := data.Response{
		Data: blog,
	}
	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getMyPublishedBlogs(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil || id == 0 {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	status, arrayIDsPosts, err := app.blog.GetBlogsOfUser(id, offset)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error con los parametros de consulta")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas blogs")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener tus blogs")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getPublishedBlogsOf(w http.ResponseWriter, r *http.Request) {
	p := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(p.ByName("id"))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "el parametro debe ser el id del usuario")
		return
	}

	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	status, arrayIDsPosts, err := app.blog.GetBlogsOfUser(id, offset)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error con los parametros de consulta")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas blogs")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener tus blogs")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

func (app *application) getMyDrafts(w http.ResponseWriter, r *http.Request) {
	id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	offset, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("off")))

	if err != nil {
		app.clientError(w, http.StatusBadRequest, "offset invalido")
		return
	}

	status, arrayIDsPosts, err := app.blog.GetDraftsOfUser(id, offset)

	if err != nil {
		if status {
			app.clientError(w, http.StatusBadRequest, "error el offset es invalido")
			return
		}
		app.serverError(w, err, "error al obtener la lista de IDs de los posts")
		return
	}

	if len(arrayIDsPosts) == 0 {
		app.clientError(w, http.StatusNotFound, "no hay mas blogs")
		return
	}

	posts, err := app.mongoClient.GetBlogsByIDArray(arrayIDsPosts)

	if err != nil {
		app.serverError(w, err, "error al obtener tus blogs")
	}

	response := data.Response{
		Data: posts,
	}

	app.sendJsonResponse(w, http.StatusOK, &response)
}

//	router.Handler(http.MethodGet, "/api/me/blog/drafts", dynamic.ThenFunc(app.getMyDrafts))

func random24() string {
	b := make([]byte, 18) // 18 bytes = 24 chars en base64 sin padding
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (app *application) updateBlog(w http.ResponseWriter, r *http.Request) {
	user_id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	blogID := p.ByName("id")

	// ES EL AUTOR DEL BLOG?
	creator, err := app.blog.IsAuthorOf(user_id, blogID)

	if err != nil {
		app.serverError(w, err, "error al validar si es el autor de el blog")
		return
	}

	if !creator {
		app.clientError(w, http.StatusUnauthorized, "No puedes editar blogs que no son tuyos")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var newBlog data.NewBlog
	err = decoder.Decode(&newBlog)
	if err != nil {
		app.clientError(w, http.StatusBadRequest, "Datos de entrada inválidos")
		return
	}

	if len(newBlog.Title) < 5 {
		app.clientError(w, http.StatusBadRequest, "El titulo no puede ser menor a 5 caracteres")
		return
	}

	// Process tags: insert if new, get ID and name for all
	processedTags := make([]string, 0, len(newBlog.Tags))
	tagIDList := make([]int, 0, len(newBlog.Tags))
	for _, tag := range newBlog.Tags {
		tagID, tagName, err := app.tags.Insert(tag) // Insert returns ID and cleaned tagName
		if err != nil {
			// Log the error but continue processing other tags, or return an error if tag insertion is critical
			app.errorLog.Printf("Error inserting or getting tag '%s': %v", tag, err)
			// Optionally, you could skip this tag or return an error to the client
			continue
		}
		tagIDList = append(tagIDList, tagID)
		processedTags = append(processedTags, tagName)
	}
	newBlog.Tags = processedTags // Update the blog's tags with the cleaned/processed names

	datos := data.Blog{
		ID:          blogID,
		AuthorID:    user_id,
		Title:       newBlog.Title,
		Description: newBlog.Description,
		ContentBody: newBlog.ContentBody,
		Tags:        newBlog.Tags,
	}

	update, err := app.mongoClient.UpdateBlog(datos)

	if err != nil {
		app.serverError(w, err, "error al actualizar el blog en la base de datos")
		return
	}

	if update.Acknowledged {

		err = app.blog.UpdateTagsOfBlog(tagIDList, datos.ID)

		if err != nil {
			app.serverError(w, err, "error al actualizar los tags del blog")
			return
		}

		response := data.Response{
			Data: data.Success{
				Id:      datos.ID,
				Message: "Blog actualizado exitosamente",
			},
		}
		app.sendJsonResponse(w, http.StatusCreated, &response)
	} else {
		app.serverError(w, err, "Error al actualizar el blog")
	}
}

func (app *application) deleteBlog(w http.ResponseWriter, r *http.Request) {
	user_id, err := validateSesion(app, r)

	if err != nil {
		app.clientError(w, http.StatusUnauthorized, "Sesion no iniciada")
		return
	}

	p := httprouter.ParamsFromContext(r.Context())
	blogID := p.ByName("id")

	// ES EL AUTOR DEL BLOG?
	creator, err := app.blog.IsAuthorOf(user_id, blogID)

	if err != nil {
		app.serverError(w, err, "error al validar si es el autor de el blog")
		return
	}

	if !creator {
		app.clientError(w, http.StatusUnauthorized, "No puedes editar blogs que no son tuyos")
		return
	}

	delete, err := app.mongoClient.RealDeleteBlog(blogID)

	if err != nil {
		app.serverError(w, err, "error al eliminar el blog en la base de datos consulte al equipo de IT de darky")
		return
	}

	if delete.Acknowledged {

		err = app.blog.DeleteBlog(blogID)

		if err != nil {
			app.serverError(w, err, "error al eliminar el blog en la base de datos consulte al equipo de IT de darky")
			return
		}
		response := data.Response{
			Data: data.Success{
				Id:      blogID,
				Message: "Blog eliminado exitosamente",
			},
		}
		app.sendJsonResponse(w, http.StatusOK, &response)
	} else {
		app.serverError(w, err, "Error al actualizar el blog")
	}
}

func (app *application) getBlogsByName(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	title := strings.TrimSpace(q.Get("title"))

	offsetStr := q.Get("off")
	offset, err := strconv.Atoi(offsetStr)

	if err != nil || offset < 0 {
		app.clientError(w, http.StatusBadRequest, "offset inválido "+strconv.Itoa(offset))
		return
	}

	if title == "" {
		app.clientError(w, http.StatusBadRequest, "la búsqueda no puede estar vacía")
		return
	}

	var blog = []data.PostByTitle{}

	err = app.mongoClient.GetBlogsByTitle(title, offset, &blog)

	if err != nil {
		app.serverError(w, err, "Error al buscar blogs con el titulo "+title+" en mongoDB")
		return
	}

	if len(blog) < 1 {
		app.clientError(w, http.StatusNotFound, "no hay blogs con este titulo o parecidos")
		return
	}

	app.blog.SetAuthorOfBlogs(&blog)

	response := data.Response{
		Data: blog,
	}
	app.sendJsonResponse(w, http.StatusOK, &response)
}
