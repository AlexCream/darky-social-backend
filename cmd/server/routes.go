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

	// Dynamic middleware
	dynamic := alice.New(app.sessionManager.LoadAndSave, app.setJSONContentType)

	// Routes

	// Maestro
	//router.Handler(http.MethodGet, "/", dynamic.ThenFunc(app.hello))

	// Manejadores para recursos de usuario
	router.Handler(http.MethodPost, "/api/auth/register", dynamic.ThenFunc(app.registerUser))
	//router.Handler(http.MethodPost, "/api/auth/verify-account", dynamic.ThenFunc(app.verifyAccount))
	router.Handler(http.MethodPost, "/api/auth/login", dynamic.ThenFunc(app.loginUser))
	router.Handler(http.MethodPost, "/api/auth/logout", dynamic.ThenFunc(app.logoutUser))

	router.Handler(http.MethodGet, "/api/auth/check", dynamic.ThenFunc(app.checkSession))
	/*
		router.Handler(http.MethodPatch, "/api/users/me/password", dynamic.ThenFunc(app.updateUserPassword))
		router.Handler(http.MethodPost, "/api/users/me/verify-changes", dynamic.ThenFunc(app.VerifyUpdateUser))
		router.Handler(http.MethodDelete, "/api/users/me",dynamic.ThenFunc(app.deleteUser))
	*/

	// Manejadores para los recursos del perfil
	router.Handler(http.MethodGet, "/api/me/profile/", dynamic.ThenFunc(app.getUserProfileMe))
	router.Handler(http.MethodPatch, "/api/me/profile/username", dynamic.ThenFunc(app.updateUserUsername))
	router.Handler(http.MethodPatch, "/api/me/profile/photo", dynamic.ThenFunc(app.updateUserPhoto))
	router.Handler(http.MethodPatch, "/api/me/profile/description", dynamic.ThenFunc(app.updateUserDescription))
	router.Handler(http.MethodPatch, "/api/me/profile/privacy", dynamic.ThenFunc(app.updateUserPrivacy))
	router.Handler(http.MethodPatch, "/api/me/profile/fullname", dynamic.ThenFunc(app.updateUserFullname))
	router.Handler(http.MethodPatch, "/api/me/profile/modeview", dynamic.ThenFunc(app.updateUserModeview))
	router.Handler(http.MethodPatch, "/api/me/profile/notifications", dynamic.ThenFunc(app.updateUserNotifications))
	router.Handler(http.MethodPut, "/api/me/profile", dynamic.ThenFunc(app.updateUserFullnameAndDescription))

	router.Handler(http.MethodGet, "/api/users/search", dynamic.ThenFunc(app.searchUsers))
	router.Handler(http.MethodGet, "/api/users/profile/:id", dynamic.ThenFunc(app.getUserProfileById))
	router.Handler(http.MethodGet, "/api/users/profile", dynamic.ThenFunc(app.getUserProfileByUsername))

	// Manejadores para los recursos de seguidores
	router.Handler(http.MethodPost, "/api/me/follow/", dynamic.ThenFunc(app.Follow))
	router.Handler(http.MethodDelete, "/api/me/follow/:id", dynamic.ThenFunc(app.UnFollow))
	router.Handler(http.MethodGet, "/api/users/followers/:id/count", dynamic.ThenFunc(app.countFollowers))
	router.Handler(http.MethodGet, "/api/users/followeds/:id/count", dynamic.ThenFunc(app.countFolloweds))
	router.Handler(http.MethodGet, "/api/users/following/:id", dynamic.ThenFunc(app.ListFollowers))
	router.Handler(http.MethodGet, "/api/users/followeds/:id", dynamic.ThenFunc(app.ListFolloweds))
	router.Handler(http.MethodGet, "/api/me/followers/count", dynamic.ThenFunc(app.countFollowersMe))
	router.Handler(http.MethodGet, "/api/me/followeds/count", dynamic.ThenFunc(app.countFollowedsMe))
	router.Handler(http.MethodGet, "/api/me/following", dynamic.ThenFunc(app.ListFollowersMe))
	router.Handler(http.MethodGet, "/api/me/followeds", dynamic.ThenFunc(app.ListFollowedsMe))

	// Manejadores para la creacion de blogs
	/*
		router.Handler(http.MethodPost, "/api/blog", dynamic.ThenFunc(app.createBlog))
		router.Handler(http.MethodGet, "/api/blog/:id", dynamic.ThenFunc(app.getBlog))
		router.Handler(http.MethodPut, "/api/blog/:id", dynamic.ThenFunc(app.updateBlog))
		router.Handler(http.MethodDelete, "/api/blog/:id", dynamic.ThenFunc(app.deleteBlog))
		router.Handler(http.MethodGet, "/api/blog/me/drafts", dynamic.ThenFunc(app.listUserDrafts))
		router.Handler(http.MethodPatch, "/api/blog/:id/visibility", dynamic.ThenFunc(app.changeBlogVisibility))
	*/

	//Manejadores para las reacciones a blogs
	/*
		router.Handler(http.MethodPost, "/api/blog/:id/me/reaction", dynamic.ThenFunc(app.reactToBlog))
		router.Handler(http.MethodDelete, "/api/blog/:id/me/reaction, dynamic.ThenFunc(app.removeBlogReaction))
	*/

	// Manejadores para el sistema de contenido
	/*
		router.Handler(http.MethodGet, "/api/blog", dynamic.ThenFunc(app.getFeedBlogs))
		router.Handler(http.MethodGet, "/api/discover", dynamic.ThenFunc(app.getDiscoverBlogs))
		router.Handler(http.MethodGet, "api/tags/:id/blogs", dynamic.ThenFunc(app.getBlogsByTag))
		router.Handler(http.MethodGet, "/api/search/blogs", dynamic.ThenFunc(app.searchBlogs))
	*/

	// Manejadores para los tags
	router.Handler(http.MethodPost, "/api/admin/tags", dynamic.ThenFunc(app.createTag))
	router.Handler(http.MethodGet, "/api/admin/tags", dynamic.ThenFunc(app.listTags))
	router.Handler(http.MethodGet, "/api/admin/tags/:id", dynamic.ThenFunc(app.getTag))
	router.Handler(http.MethodDelete, "/api/admin/tags/:id", dynamic.ThenFunc(app.deleteTag))
	router.Handler(http.MethodPut, "/api/admin/tags/:id", dynamic.ThenFunc(app.updateTagDescription))

	//router.Handler(http.MethodPost, "/api/pruebaMongo", dynamic.ThenFunc(app.pruebaMongoDB))

	// Manejadores para los reportes
	/*
		router.Handler(http.MethodPost, "/api/blog/:id/report", dynamic.ThenFunc(app.reportBlog))
		router.Handler(http.MethodGet, "/api/admin/reports", dynamic.ThenFunc(app.listReports))
		router.Handler(http.MethodPut, "/api/admin/report/:id/status", dynamic.ThenFunc(app.updateReportStatus))
	*/

	//Manejadrores para las sanciones
	/*
		router.Handler(http.MethodPatch, "/api/admin/user/:id/status", dynamic.ThenFunc(app.updateUserStatus))
		router.Handler(http.MethodDelete, "/api/admin/blog/:id", dynamic.ThenFunc(app.adminDeleteBlog))
	*/

	// Manejadores para las notificaciones
	/*
		router.Handler(http.MethodGet, "/api/user/me/notifications", dynamic.ThenFunc(app.listNotifications))
		router.Handler(http.MethodPatch, "/api/user/me/notifications/:id/read", dynamic.ThenFunc(app.markNotificationAsRead))
		router.Handler(http.MethodPatch, "/api/user/me/notifications/read", dynamic.ThenFunc(app.markAllNotificationsAsRead))
	*/

	/*
		router.Handler(http.MethodPatch, "/api/users/me/password", dynamic.ThenFunc(app.updateUserPassword))
		router.Handler(http.MethodPost, "/api/users/me/verify-changes", dynamic.ThenFunc(app.VerifyUpdateUser))
		router.Handler(http.MethodDelete, "/api/users/me",dynamic.ThenFunc(app.deleteUser))
	*/

	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)

	log.Println("Rutas añadidas de forma exitosa")
	return standard.Then(router)

}
