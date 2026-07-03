package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/luispaulo/meu-primeiro-crud-go/docs"
	"github.com/luispaulo/meu-primeiro-crud-go/src/configuration/database/mongodb"
	"github.com/luispaulo/meu-primeiro-crud-go/src/configuration/logger"
	"github.com/luispaulo/meu-primeiro-crud-go/src/controller/routes"
)

// @title Meu Primeiro CRUD em Go | luispaulo
// @version 1.0
// @description API for crud operations on users
// @host localhost:8080
// @BasePath /
// @schemes http
// @license MIT
func main() {
	logger.Info("About to start user application")

	godotenv.Load()

	database, err := mongodb.NewMongoDBConnection(context.Background())
	if err != nil {
		log.Fatalf(
			"Error trying to connect to database, error=%s \n",
			err.Error())
		return
	}

	userController := initDependencies(database)

	router := gin.Default()
	gin.SetMode(gin.ReleaseMode)
	routes.InitRoutes(&router.RouterGroup, userController)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
