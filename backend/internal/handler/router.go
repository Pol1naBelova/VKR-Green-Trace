package handler

import (
	"green-trace/internal/middleware"
	"green-trace/internal/models"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) InitRoutes() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.LoggerMiddleware)
	r.Use(middleware.CORSMiddleware)

	r.Get("/health", h.Health)

	r.Route("/api", func(r chi.Router) {
		// =========================
		// AUTH
		// =========================
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", h.Register)
			r.Post("/login", h.Login)
		})

		// =========================
		// PUBLIC ROUTES
		// =========================

		// Waste types
		r.Get("/waste-types", h.ListWasteTypes)

		// Recycling points
		r.Get("/points", h.ListRecyclingPoints)
		r.Get("/points/{id}", h.GetRecyclingPoint)

		// Articles
		r.Get("/articles", h.ListArticles)
		r.Get("/articles/{id}", h.GetArticle)

		r.Get("/events", h.ListEvents)
		r.Get("/events/{id}", h.GetEvent)

		// Brands
		r.Get("/brands", h.ListBrands)
		r.Get("/brands/{id}", h.GetBrand)
		r.Get("/brand-categories", h.ListBrandCategories)

		r.Post("/feedback", h.CreateFeedback)

		// =========================
		// AUTHORIZED USER ROUTES
		// =========================

		authMiddleware := middleware.AuthMiddleware(h.cfg.Auth.JWTSecret)

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)

			r.Put("/profile", h.UpdateProfile)

			// Point requests
			r.Post("/point-requests", h.CreatePointRequest)
			r.Get("/point-requests/my", h.ListMyPointRequests)
			r.Put("/point-requests/{id}", h.UpdatePointRequest)

			// Personal recycling accounting
			r.Post("/recycling-records", h.CreateRecyclingRecord)
			r.Get("/recycling-records/my", h.ListMyRecyclingRecords)
			r.Delete("/recycling-records/{id}", h.DeleteRecyclingRecord)
			r.Get("/recycling-stats/my", h.GetMyRecyclingStats)
			r.Get("/recycling-analytics/my", h.GetMyRecyclingStats)
			r.Get("/recommendations/my", h.GetMyRecommendations)
		})

		// =========================
		// MODERATOR / ADMIN ROUTES
		// =========================

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(
				middleware.RoleMiddleware(
					models.RoleModerator,
					models.RoleAdmin,
				),
			)

			// Recycling points moderation
			r.Post("/events", h.CreateEvent)
			r.Put("/events/{id}", h.UpdateEvent)
			r.Delete("/events/{id}", h.DeleteEvent)

			r.Post("/points", h.CreateRecyclingPoint)
			r.Put("/points/{id}", h.UpdateRecyclingPoint)
			r.Delete("/points/{id}", h.DeleteRecyclingPoint)

			// Point requests moderation
			r.Get("/point-requests", h.ListPointRequests)
			r.Get("/point-requests/{id}", h.GetPointRequest)

			r.Post("/point-requests/{id}/approve", h.ApprovePointRequest)
			r.Post("/point-requests/{id}/reject", h.RejectPointRequest)
			r.Post("/point-requests/{id}/revision", h.RequestPointRevision)

			// Articles
			r.Post("/articles", h.CreateArticle)
			r.Put("/articles/{id}", h.UpdateArticle)
			r.Delete("/articles/{id}", h.DeleteArticle)

			// Brands
			r.Post("/brands", h.CreateBrand)
			r.Put("/brands/{id}", h.UpdateBrand)
			r.Delete("/brands/{id}", h.DeleteBrand)

			r.Post("/brand-categories", h.CreateBrandCategory)
			r.Delete("/brand-categories/{id}", h.DeleteBrandCategory)
		})

		r.Get("/feedback", h.ListFeedback)
		r.Get("/feedback/{id}", h.GetFeedback)
		r.Put("/feedback/{id}", h.UpdateFeedback)
		r.Delete("/feedback/{id}", h.DeleteFeedback)

		// =========================
		// ADMIN ROUTES
		// =========================

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(
				middleware.RoleMiddleware(
					models.RoleAdmin,
				),
			)

			// Waste types management
			r.Post("/waste-types", h.CreateWasteType)
			r.Put("/waste-types/{id}", h.UpdateWasteType)
			r.Delete("/waste-types/{id}", h.DeleteWasteType)
		})
	})

	return r
}
