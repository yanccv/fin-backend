package router

import (
	"net/http"

	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/handler"
	"github.com/fin-ai/api/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func Setup(r chi.Router, h *handler.Handlers) {
	cfg := config.Load()
	secret := []byte(cfg.JWTSecret)

	r.Handle("/api/files/*", http.StripPrefix("/api/files/", http.FileServer(http.Dir(cfg.FileUploadPath))))

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", h.Health)

		// CSRF: No aplica. API stateless con JWT Bearer en header Authorization.
		// No se usan cookies de sesión, por lo tanto no hay vulnerabilidad CSRF.

		// Rate limit específico: 5 RPS para auth routes (login/register).
		// El rate limiter global (30 RPS en setup.go) también aplica.
		authLimiter := middleware.NewRateLimiter(5)
		api.With(middleware.RateLimit(authLimiter)).Post("/usuarios/login", h.Login)
		api.With(middleware.OptionalAuth(secret)).With(middleware.RateLimit(authLimiter)).Post("/usuarios/add", h.RegisterUser)
		api.Get("/usuarios/perfilProfesional", h.GetProfessionalProfile)
		api.Get("/usuarios/perfilProfesional/{id}", h.GetProfessionalProfile)
		api.Get("/usuarios/getAsesores", h.GetAsesores)
		api.Get("/usuarios/getUserByArea/{id}", h.GetUsersByArea)

		api.Get("/pais/list", h.ListCountries)
		api.Get("/pais/list/{id}", h.ListCountries)

		api.Get("/ciudades", h.ListCities)
		api.Get("/ciudades/list", h.ListCities)
		api.Get("/ciudades/list/{id}", h.ListCities)

		api.Get("/aasesoria", h.ListAdvisoryAreas)
		api.Get("/aasesoria/list", h.ListAdvisoryAreas)

		api.Get("/profesiones", h.ListProfessions)
		api.Get("/profesiones/list", h.ListProfessions)

		api.Get("/perfiles", h.ListProfiles)
		api.Get("/perfiles/list", h.ListProfiles)

		api.Get("/pages", h.ListPages)
		api.Get("/pages/list", h.ListPages)
		api.Get("/pages/list/{id}", h.ListPages)

		api.Get("/course/list", h.ListCourses)
		api.Get("/course/publish", h.ListPublishedCourses)
		api.Get("/course/publish/{id}", h.ListPublishedCourses)

		api.Get("/session/publish", h.ListPublishedSessions)
		api.Get("/session/publish/{id}", h.ListPublishedSessions)

		api.Get("/publicity-type", h.ListAdTypes)
		api.Get("/publicity-type/list", h.ListAdTypes)
		api.Get("/publicity-type/list/{id}", h.ListAdTypes)

		api.Get("/publicity-price", h.ListAdPrices)
		api.Get("/publicity-price/list", h.ListAdPrices)
		api.Get("/publicity-price/list/{id}", h.ListAdPrices)

		api.Get("/publicity-seccion", h.ListAdSections)
		api.Get("/publicity-seccion/list", h.ListAdSections)
		api.Get("/publicity-seccion/list/{id}", h.ListAdSections)

		api.Post("/contact", h.SubmitContact)
		api.Post("/contact/add", h.SubmitContact)

		api.Post("/suscripciones", h.Subscribe)
		api.Post("/suscripciones/add", h.Subscribe)

		api.Post("/agendas/{idUsuario}", h.AddAgendaDates)
		api.Post("/agendas/add/{idUser}", h.AddAgendaDates)
		api.Post("/agendas/saveCita", h.BookAppointment)

		api.Get("/estados/list/{id}", h.ListEstados)

		api.Group(func(auth chi.Router) {
			auth.Use(middleware.Auth(secret))

			auth.Get("/usuarios", h.ListUsers)
			auth.Post("/usuarios/update", h.UpdateUser)
			auth.Put("/usuarios/update", h.UpdateUser)
			auth.Put("/usuarios/updatepass", h.UpdatePassword)

			// Control de accesos: listado/gestión de usuarios exige visibilidad
			// del menú "Listado de Usuarios" (id 23).
			auth.With(h.RequirePermission(23, "visibility")).Get("/usuarios/list", h.ListUsers)
			auth.With(h.RequirePermission(23, "visibility")).Get("/usuarios/searchUsers", h.SearchUsers)
			auth.With(h.RequirePermission(23, "delete")).Delete("/usuarios/delete/{id}", h.DeleteUser)

			auth.Post("/usuarios/addFormacion", h.AddEducation)
			auth.Delete("/usuarios/deleteFormacion", h.DeleteEducation)
			auth.Delete("/usuarios/deleteformacion/{id}", h.DeleteEducation)
			auth.Post("/usuarios/addExperiencia", h.AddExperience)
			auth.Delete("/usuarios/deleteExperiencia", h.DeleteExperience)
			auth.Delete("/usuarios/deleteExperiencia/{id}", h.DeleteExperience)
			auth.Post("/usuarios/savePerfilProfesional", h.SaveProfessionalProfile)

			auth.Get("/publicidad/listall", h.ListAllAds)
			auth.Get("/publicidad/list", h.ListActiveAds)
			auth.Post("/publicidad/add", h.CreateAd)
			auth.Post("/publicidad/edit", h.UpdateAd)
			auth.Delete("/publicidad/delete/{id}", h.DeleteAd)
			auth.Post("/publicidad/upload/{id}", h.UploadAdFile)
			auth.Get("/publicidad/search", h.SearchAds)

			auth.Post("/categorias/list", h.ListCategories)
			auth.Get("/categorias/list", h.ListCategories)
			auth.Post("/categorias/listall", h.ListAllCategories)
			auth.Get("/categorias/listall", h.ListAllCategories)
			auth.Get("/categorias/get/{id}", h.GetCategory)
			auth.Get("/categorias/search", h.SearchCategories)
			auth.Post("/categorias/add", h.CreateCategory)
			auth.Put("/categorias/edit", h.UpdateCategory)
			auth.Post("/categorias/edit", h.UpdateCategory)
			auth.Delete("/categorias/{id}", h.DeleteCategory)
			auth.Delete("/categorias/delete/{id}", h.DeleteCategory)

			auth.Post("/subcategorias/list", h.ListSubcategories)
			auth.Post("/subcategorias/listall", h.ListAllSubcategories)
			auth.Post("/subcategorias/search", h.ListSubcategories)
			auth.Get("/subcategorias/getByCategoria/{id}", h.GetSubcategoriesByCategory)
			auth.Post("/subcategorias/add", h.CreateSubcategory)
			auth.Post("/subcategorias/edit", h.UpdateSubcategory)
			auth.Delete("/subcategorias/delete/{id}", h.DeleteSubcategory)

			auth.Post("/session/renew", h.RenewToken)
			auth.Post("/session", h.GetSessionsByIDs)
			auth.Post("/session/sessions", h.GetSessionsByIDs)
			auth.Put("/session/updatePrice", h.UpdateCoursePrice)
			auth.Get("/session/details/{id}", h.GetSessionDetails)

			auth.Post("/pay", h.CreatePayPalPayment)
			auth.Post("/pay/pay", h.CreatePayPalPayment)
			auth.Post("/pay/register", h.RegisterPayment)
			auth.Post("/pay/registerPay", h.RegisterPayment)
			auth.Get("/pay/prices", h.ListFormattedPrices)

			auth.Get("/agendas/{idUsuario}", h.ListActiveAgenda)
			auth.Get("/agendas/listActiva/{id}", h.ListActiveAgenda)

			auth.Get("/rsociales/{idUsuario}", h.ListSocialNetworks)
			auth.Get("/rsociales/listall", h.ListAllSocialNetworks)
			auth.Get("/rsociales/listRssByUser/{userId}", h.ListSocialNetworks)
			auth.Post("/rsociales/save", h.SaveSocialNetwork)
			auth.Post("/rsociales/add", h.SaveSocialNetwork)
			auth.Post("/rsociales/saveRss", h.SaveSocialNetwork)
			auth.Post("/rsociales/update", h.SaveUserSocialLinks)
			auth.Delete("/rsociales/{id}", h.DeleteSocialNetwork)
			auth.Delete("/rsociales/deleteRss/{id}", h.DeleteSocialNetwork)

			auth.Get("/menu/list", h.ListMenus)
			auth.Get("/menu/listByUser/{idUsuario}", h.ListMenusByUser)

			// Gestión de menús (id 17) y perfiles (id 18) restringida por permiso.
			auth.With(h.RequirePermission(17, "add")).Post("/menu/add", h.CreateMenu)
			auth.With(h.RequirePermission(17, "edit")).Post("/menu/edit", h.UpdateMenu)
			auth.With(h.RequirePermission(17, "edit")).Post("/menu/move", h.ReorderMenu)

			auth.Get("/perfiles/userlist/{idUsuario}", h.GetUserProfiles)
			auth.Get("/aasesoria/available/{id}", h.ListAvailableAreas)
			auth.Get("/perfiles/list", h.ListProfiles)
			auth.Get("/perfiles/getMenus/{idPerfil}", h.GetProfileMenus)
			auth.With(h.RequirePermission(18, "add")).Post("/perfiles/add", h.SaveProfile)
			auth.With(h.RequirePermission(18, "edit")).Post("/perfiles/edit", h.SaveProfile)
			auth.With(h.RequirePermission(18, "edit")).Post("/perfiles/saveMenus", h.SaveProfileMenus)
			auth.With(h.RequirePermission(18, "delete")).Delete("/perfiles/delete/{id}", h.DeleteProfile)

			auth.Get("/permisos/me", h.GetMyPermissions)
			auth.With(h.RequirePermission(18, "edit")).Post("/permisos/sincronizar-usuario", h.SyncUserPermissions)
			auth.Get("/permisos/list", h.ListPermisos)
			auth.Get("/permisos/list/{id}", h.ListPermisos)
			auth.With(h.RequirePermission(18, "visibility")).Get("/permisos/overrides/{idUsuario}", h.ListUserOverrides)
			auth.With(h.RequirePermission(18, "edit")).Post("/permisos/overrides", h.SaveUserOverrides)
			auth.With(h.RequirePermission(18, "edit")).Delete("/permisos/overrides/{idUsuario}/{idMenu}", h.DeleteUserOverride)

			auth.Post("/entes", h.CreateEntity)
			auth.Post("/entes/add", h.CreateEntity)
			auth.Get("/entes/list", h.ListEntes)
			auth.Get("/entes/get/{id}", h.GetEnte)

			auth.Post("/impuestos", h.CreateTax)
			auth.Post("/impuestos/add", h.CreateTax)
			auth.Get("/impuestos/list", h.ListImpuestos)

			auth.Get("/servicios", h.ListServices)
			auth.Get("/servicios/list", h.ListServices)
			auth.Get("/servicios/list/{id}", h.ListServices)
			auth.Get("/servicios/listall", h.ListAllServicios)
			auth.Post("/servicios/add", h.SaveServicio)
			auth.Post("/servicios/edit", h.SaveServicio)
			auth.Delete("/servicios/delete/{id}", h.DeleteServicio)
			auth.Get("/servicios/search", h.SearchServicios)

			auth.Get("/profesiones/list", h.ListProfessions)
			auth.Get("/profesiones/listall", h.ListAllProfessions)
			auth.Post("/profesiones/save", h.SaveProfession)
			auth.Get("/profesiones/search", h.SearchProfessions)
			auth.Delete("/profesiones/{id}", h.DeleteProfession)
			auth.Delete("/profesiones/delete/{id}", h.DeleteProfession)

			auth.Get("/pages/listall", h.ListPagesAll)
			auth.Post("/pages/add", h.SavePage)
			auth.Post("/pages/edit", h.SavePage)
			auth.Delete("/pages/delete/{id}", h.DeletePage)
			auth.Get("/pages/search", h.SearchPages)

			auth.Post("/entes/createfull", h.CreateEntityFull)

			auth.Get("/aasesoria/listall", h.ListAllAasesoria)
			auth.Post("/aasesoria/add", h.SaveAasesoria)
			auth.Post("/aasesoria/edit", h.SaveAasesoria)
			auth.Delete("/aasesoria/delete/{id}", h.DeleteAasesoria)
			auth.Get("/aasesoria/search", h.SearchAasesoria)
			auth.Get("/aasesoria/user/{id}", h.GetUserAreas)

			auth.Get("/publicity-price-all", h.ListAllAdPrices)
			auth.Get("/publicity-price/listall", h.ListAllAdPrices)
			auth.Post("/publicity-price/save", h.SaveAdPrice)
			auth.Post("/publicity-price/add", h.SaveAdPrice)
			auth.Post("/publicity-price/edit", h.SaveAdPrice)
			auth.Delete("/publicity-price/{id}", h.DeleteAdPrice)
			auth.Delete("/publicity-price/delete/{id}", h.DeleteAdPrice)
			auth.Get("/publicity-price/search", h.SearchPublicityPrices)
			auth.Get("/publicity-price/list-formatted", h.ListFormattedPrices)

			auth.Post("/tpublicidad", h.CreateAdType)
			auth.Get("/publicity-type/listall", h.ListAllPublicityTypes)
			auth.Post("/publicity-type/save", h.SaveAdType)
			auth.Post("/publicity-type/add", h.SaveAdType)
			auth.Post("/publicity-type/edit", h.SaveAdType)
			auth.Delete("/publicity-type/{id}", h.DeleteAdType)
			auth.Delete("/publicity-type/delete/{id}", h.DeleteAdType)
			auth.Get("/publicity-type/search", h.SearchPublicityTypes)

			auth.Get("/publicity-seccion/listall", h.ListAllPublicitySecciones)
			auth.Post("/publicity-seccion/add", h.SavePublicitySeccion)
			auth.Post("/publicity-seccion/edit", h.SavePublicitySeccion)
			auth.Delete("/publicity-seccion/delete/{id}", h.DeletePublicitySeccion)
			auth.Get("/publicity-seccion/search", h.SearchPublicitySecciones)
		})
	})
}
