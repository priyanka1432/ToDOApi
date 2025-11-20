package handler

import (
	"net/http"
	"strconv"

	"github.com/Priyanka/todoApi/internal/task/model"
	"github.com/Priyanka/todoApi/internal/task/service"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	Service service.TaskService
}

func NewTaskHandler(service service.TaskService) *TaskHandler {
	return &TaskHandler{Service: service}
}

func (handler *TaskHandler) CreateTask(c *gin.Context) {
	var task model.Task
	if err := c.BindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "please provide correct details", "error": err.Error()})
		return
	}
	err := handler.Service.CreateTask(&task)
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return

	}
	c.JSON(http.StatusCreated, &task)

}

func (handler *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks, err := handler.Service.GetAllTasks()
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch tasks",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tasks,
	})

}
func (handler *TaskHandler) UpdateTasks(c *gin.Context) {
	var task model.Task
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "please provide correct details", "error": err.Error()})
		return

	}
	if err := c.BindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "please provide correct details", "error": err.Error()})
		return
	}

	err = handler.Service.UpdateTask(uint(id), &task)
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return

	}
	c.JSON(http.StatusOK, task)

}

func (handler *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "please provide correct details", "error": err.Error()})
		return

	}
	if err := handler.Service.DeleteTask(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete task",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Deleted  successfully",
	})

}
func (handler *TaskHandler) GetTaskById(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "please provide correct details", "error": err.Error()})
		return

	}
	tasks, err := handler.Service.GetTaskById(uint(id))
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch tasks",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": tasks,
	})

}
