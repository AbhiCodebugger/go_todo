package main

import (
	"todo/config"
	"todo/handlers"
	"todo/logger"

	"todo/middleware"
	"todo/repository"
	"todo/routes"
	"todo/services"

	"github.com/gin-gonic/gin"
)

/*
Start App
     │
     ▼
Connect Database
     │
     ▼
Setup Routes
     │
     ▼
Start Server
*/
// ================================== //
/*
Create Repository
Create Service using Repository
Create Handler using Service
Register Routes using Handler
Start Server
*/

func main() {

	config.LoadEnv()

	logger.Init()

	config.ConnectDB()

	router := gin.Default()

	refreshTokenRepo := repository.NewRefreshTokenRepository(config.DB)

	//Users
	userRepo := repository.NewUserRepository(config.DB)
	userService := services.NewUserService(userRepo, refreshTokenRepo)
	authHandler := handlers.NewAuthHandler(userService)

	// audit
	auditRepo := repository.NewAuditRepository(config.DB)

	//Todos
	repo := repository.NewTodoRepository(config.DB)
	service := services.NewTodoService(repo, auditRepo, config.DB)
	handler := handlers.NewTodoHandler(service)

	//router
	router.Use(middleware.Logger())
	router.Use(middleware.ErrorHandler())

	routes.SetupRoutes(router, handler, authHandler)

	port := config.GetEnv("APP_PORT")

	router.Run(":" + port)

}
