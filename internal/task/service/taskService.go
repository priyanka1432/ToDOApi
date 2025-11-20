package service

import (
	"errors"
	"strings"

	"github.com/Priyanka/todoApi/internal/task/model"
	"github.com/Priyanka/todoApi/internal/task/repository"
)

type TaskService interface {
	CreateTask(*model.Task) error
	GetAllTasks() ([]model.Task, error)
	UpdateTask(id uint, task *model.Task) error
	DeleteTask(id uint) error
	GetTaskById(id uint) (*model.Task, error)
}
type taskService struct {
	Repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{Repo: repo}

}

func (service *taskService) CreateTask(task *model.Task) error {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return errors.New("title cannot be empty")
	}
	return service.Repo.CreateTask(task)

}
func (service *taskService) GetAllTasks() ([]model.Task, error) {
	return service.Repo.GetAllTasks()

}
func (service *taskService) UpdateTask(id uint, task *model.Task) error {

	return service.Repo.UpdateTask(id, task)

}
func (service *taskService) DeleteTask(id uint) error {

	return service.Repo.DeleteTask(id)
}
func (service *taskService) GetTaskById(id uint) (*model.Task, error) {
	return service.Repo.GetTaskById(id)
}
