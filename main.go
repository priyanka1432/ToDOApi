package main

import (
	"github.com/Priyanka/todoApi/internal/db"
	"github.com/Priyanka/todoApi/internal/task/controller"
	"github.com/Priyanka/todoApi/internal/task/handler"
	"github.com/Priyanka/todoApi/internal/task/repository"
	"github.com/Priyanka/todoApi/internal/task/service"
	"github.com/gin-gonic/gin"
)

func main() {

	db := db.InitDb()

	router := gin.Default()
	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo)
	taskCHandler := handler.NewTaskHandler(taskService)

	controller.RegisterTaskRouter(router, taskCHandler)

	router.Run(":8082")

}
