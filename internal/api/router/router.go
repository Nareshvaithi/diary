package router

import (
	"github.com/Nareshvaithi/diary/internal/api/handler"
	"github.com/Nareshvaithi/diary/internal/api/middlerware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Handler *handler.Handler
}

func NewRouter(handler *handler.Handler) *Router {
	return &Router{
		Handler: handler,
	}
}

func (r *Router) InitRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	handler := r.Handler
	// public routes login
	router.POST("/login", handler.Login)
	router.POST("/register", handler.Register)

	// private routes
	appRoutes := router.Group("/api/v1")
	appRoutes.Use(middlerware.JWTAuthMiddleware())
	appRoutes.GET("/test", handler.Check)
	appRoutes.POST("/diary", handler.AddDiary)
	return router
}
