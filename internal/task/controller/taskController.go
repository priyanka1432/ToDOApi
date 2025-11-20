package controller

import (
	"github.com/Priyanka/todoApi/internal/task/handler"
	"github.com/gin-gonic/gin"
)

func RegisterTaskRouter(router *gin.Engine, h *handler.TaskHandler) {

	api := router.Group("/api/v1")
	{
		tasks := api.Group("/tasks")
		{
			tasks.POST("", h.CreateTask)
			tasks.GET("", h.GetAllTasks)
			tasks.PUT("/:id", h.UpdateTasks)
			tasks.DELETE("/:id", h.DeleteTask)
			tasks.GET("/:id", h.GetTaskById)
		}

	}
}
