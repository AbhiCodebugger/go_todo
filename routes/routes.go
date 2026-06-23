package routes

import (
	"todo/handlers"
	"todo/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, handler *handlers.TodoHandler, authHandler *handlers.AuthHandler) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
	}
	authProtected := router.Group("/auth")
	authProtected.Use(middleware.Auth())
	{
		authProtected.GET("/me", authHandler.GetCurrentUser)
	}
	todo := router.Group("/todos")
	todo.Use(middleware.Auth())
	{
		todo.GET("", handler.GetTodos)
		todo.GET("/:id", handler.GetTodoByID)
		todo.PUT("/:id", handler.UpdateTodo)
		todo.POST("", handler.CreateTodo)
		todo.DELETE("/:id", handler.DeleteTodo)
	}
}
