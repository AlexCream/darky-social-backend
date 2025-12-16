package main

import (
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	// Caso especial para manejar el 404
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notFound(w)
	})

	router.ServeFiles("/api/uploads/*filepath", http.Dir("./uploads"))

	// Dynamic middleware
	dynamic := alice.New(app.sessionManager.LoadAndSave, app.setJSONContentType)

	// Manejadores para recursos de usuario
	router.Handler(http.MethodPost, "/api/auth/register", dynamic.ThenFunc(app.registerUser))
	router.Handler(http.MethodPost, "/api/auth/login", dynamic.ThenFunc(app.loginUser))
	router.Handler(http.MethodPost, "/api/auth/logout", dynamic.ThenFunc(app.logoutUser))
	router.Handler(http.MethodGet, "/api/auth/check", dynamic.ThenFunc(app.checkSession))
	router.Handler(http.MethodPatch, "/api/me/password", dynamic.ThenFunc(app.updateUserPassword))

	/*
		router.Handler(http.MethodPost, "/api/users/me/verify-changes", dynamic.ThenFunc(app.VerifyUpdateUser))
		router.Handler(http.MethodPatch, "/api/me/account/verify", dynamic.ThenFunc(app.VerifyEmail))
		router.Handler(http.MethodDelete, "/api/users/me",dynamic.ThenFunc(app.deleteUser))
	*/

	// Manejadores para los recursos del perfil
	router.Handler(http.MethodPatch, "/api/me/profile/username", dynamic.ThenFunc(app.updateUserUsername))
	router.Handler(http.MethodPatch, "/api/me/profile/photo", dynamic.ThenFunc(app.updateUserPhoto))
	router.Handler(http.MethodPatch, "/api/me/profile/description", dynamic.ThenFunc(app.updateUserDescription))
	router.Handler(http.MethodPatch, "/api/me/profile/privacy", dynamic.ThenFunc(app.updateUserPrivacy))
	router.Handler(http.MethodPatch, "/api/me/profile/modeview", dynamic.ThenFunc(app.updateUserModeview))
	router.Handler(http.MethodPatch, "/api/me/profile/notifications", dynamic.ThenFunc(app.updateUserNotifications))
	router.Handler(http.MethodPut, "/api/me/profile", dynamic.ThenFunc(app.updateUserUsernameAndDescription))

	// Manejadroes para consular perfil
	router.Handler(http.MethodGet, "/api/me/profile", dynamic.ThenFunc(app.getUserProfileMe))
	router.Handler(http.MethodGet, "/api/users/profile/:id", dynamic.ThenFunc(app.getUserProfileById))
	router.Handler(http.MethodGet, "/api/me/conf", dynamic.ThenFunc(app.GetProfileMeConf))
	router.Handler(http.MethodGet, "/api/users/blogs/:id", dynamic.ThenFunc(app.getPublishedBlogsOf))
	router.Handler(http.MethodGet, "/api/me/blogs", dynamic.ThenFunc(app.getMyPublishedBlogs))
	router.Handler(http.MethodGet, "/api/users/profile", dynamic.ThenFunc(app.getUserProfileByUsername))

	// Manejadores para los recursos de seguidores
	router.Handler(http.MethodPost, "/api/me/follow/:id", dynamic.ThenFunc(app.Follow))
	router.Handler(http.MethodDelete, "/api/me/follow/:id", dynamic.ThenFunc(app.UnFollow))

	// Consultas de seguidores a terceros
	router.Handler(http.MethodGet, "/api/users/followers/:id/count", dynamic.ThenFunc(app.countFollowers))
	router.Handler(http.MethodGet, "/api/users/followeds/:id/count", dynamic.ThenFunc(app.countFolloweds))
	router.Handler(http.MethodGet, "/api/users/following/:id", dynamic.ThenFunc(app.ListFollowers))
	router.Handler(http.MethodGet, "/api/users/followeds/:id", dynamic.ThenFunc(app.ListFolloweds))

	// Consultas de mis seguidos
	router.Handler(http.MethodGet, "/api/me/followers/count", dynamic.ThenFunc(app.countFollowersMe))
	router.Handler(http.MethodGet, "/api/me/followeds/count", dynamic.ThenFunc(app.countFollowedsMe))
	router.Handler(http.MethodGet, "/api/me/following", dynamic.ThenFunc(app.ListFollowersMe))
	router.Handler(http.MethodGet, "/api/me/followeds", dynamic.ThenFunc(app.ListFollowedsMe))

	// Manejadores para crear nuevos blogs
	router.Handler(http.MethodPost, "/api/blog", dynamic.ThenFunc(app.CrearNuevoBlog))
	router.Handler(http.MethodPost, "/api/draft", dynamic.ThenFunc(app.CrearNuevoDraft))
	router.Handler(http.MethodPatch, "/api/post/:id/publish", dynamic.ThenFunc(app.ChangeBlogVisibility))

	router.Handler(http.MethodPut, "/api/blog/:id", dynamic.ThenFunc(app.updateBlog))
	router.Handler(http.MethodDelete, "/api/blog/:id", dynamic.ThenFunc(app.deleteBlog))

	// Manejadores para el contenido
	router.Handler(http.MethodGet, "/api/blog", dynamic.ThenFunc(app.getBlogsByName))
	router.Handler(http.MethodGet, "/api/blog/:id", dynamic.ThenFunc(app.getBlog))
	router.Handler(http.MethodGet, "/api/feed", dynamic.ThenFunc(app.getFeedBlogs))
	router.Handler(http.MethodGet, "/api/feed/tag/:id", dynamic.ThenFunc(app.getBlogsWitTagID))
	router.Handler(http.MethodGet, "/api/feed/tags", dynamic.ThenFunc(app.getTags))
	//router.Handler(http.MethodGet, "/api/search/blogs", dynamic.ThenFunc(app.searchBlogs))

	// Manejadores para obtener mis blogs
	router.Handler(http.MethodGet, "/api/me/blog", dynamic.ThenFunc(app.getMyPublishedBlogs))
	router.Handler(http.MethodGet, "/api/me/drafts", dynamic.ThenFunc(app.getMyDrafts))

	// Manejador para las reacciones
	router.Handler(http.MethodPost, "/api/blog/me/reaction/:id", dynamic.ThenFunc(app.reactToBlog))

	router.Handler(http.MethodPost, "/api/boookmark/me/:id", dynamic.ThenFunc(app.addBookmark))
	router.Handler(http.MethodGet, "/api/bookmark/me", dynamic.ThenFunc(app.getBookmarks))
	router.Handler(http.MethodDelete, "/api/bookmark/me/:id", dynamic.ThenFunc(app.deleteBookmark))

	/*
		// Manejadores para los reportes
			router.Handler(http.MethodPost, "/api/blog/:id/report", dynamic.ThenFunc(app.reportBlog))
			router.Handler(http.MethodGet, "/api/admin/reports", dynamic.ThenFunc(app.listReports))
			router.Handler(http.MethodPut, "/api/admin/report/:id/status", dynamic.ThenFunc(app.updateReportStatus))
		//Manejadrores para las sanciones
			router.Handler(http.MethodPatch, "/api/admin/user/:id/status", dynamic.ThenFunc(app.updateUserStatus))
			router.Handler(http.MethodDelete, "/api/admin/blog/:id", dynamic.ThenFunc(app.adminDeleteBlog))
		// Manejadores para las notificaciones
			router.Handler(http.MethodGet, "/api/user/me/notifications", dynamic.ThenFunc(app.listNotifications))
			router.Handler(http.MethodPatch, "/api/user/me/notifications/:id/read", dynamic.ThenFunc(app.markNotificationAsRead))
			router.Handler(http.MethodPatch, "/api/user/me/notifications/read", dynamic.ThenFunc(app.markAllNotificationsAsRead))
		// Manejadores para los tags
			router.Handler(http.MethodPost, "/api/admin/tags", dynamic.ThenFunc(app.createTag))
			router.Handler(http.MethodGet, "/api/admin/tags", dynamic.ThenFunc(app.listTags))
			router.Handler(http.MethodGet, "/api/admin/tags/:id", dynamic.ThenFunc(app.getTag))
			router.Handler(http.MethodDelete, "/api/admin/tags/:id", dynamic.ThenFunc(app.deleteTag))
			router.Handler(http.MethodPut, "/api/admin/tags/:id", dynamic.ThenFunc(app.updateTagDescription))
	*/

	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)

	log.Println("Rutas añadidas de forma exitosa")
	return standard.Then(router)

}
