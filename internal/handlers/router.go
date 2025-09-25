package handlers

import (
	"Acouning/internal/services"
	"github.com/gin-gonic/gin"
)

type RouterConfig struct {
	Users          *services.UserService
	Expenses       *services.ExpensesService
	Journal        *services.JournalService
	Payments       *services.PaymentsService
	Reports        *services.ReportsService
	Revenues       *services.RevenuesService
	UserActions    *services.UserActionsService
	Counterparties *services.CounterpartiesService
	Projects       *services.ProjectsService
}

func SetupRouter(cfg RouterConfig) *gin.Engine {
	r := gin.Default()

	// handlers
	authH := &AuthHandlers{Users: cfg.Users}

	// public
	auth := r.Group("/auth")
	{
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)
	}

	// protected
	api := r.Group("/api")
	api.Use(AuthMiddleware())
	{
		api.GET("/me", authH.Me)
		// mount resource routes
		if cfg.Users != nil {
			RegisterUserRoutes(api, cfg.Users)
		}
		if cfg.Expenses != nil {
			RegisterExpensesRoutes(api, cfg.Expenses)
		}
		if cfg.Journal != nil {
			RegisterJournalRoutes(api, cfg.Journal)
		}
		if cfg.Payments != nil {
			RegisterPaymentsRoutes(api, cfg.Payments)
		}
		if cfg.Reports != nil {
			RegisterReportsRoutes(api, cfg.Reports)
		}
		if cfg.Revenues != nil {
			RegisterRevenuesRoutes(api, cfg.Revenues)
		}
		if cfg.UserActions != nil {
			RegisterUserActionsRoutes(api, cfg.UserActions)
		}
		if cfg.Counterparties != nil {
			RegisterCounterpartiesRoutes(api, cfg.Counterparties)
		}
		if cfg.Projects != nil {
			RegisterProjectsRoutes(api, cfg.Projects)
		}
	}

	return r
}
