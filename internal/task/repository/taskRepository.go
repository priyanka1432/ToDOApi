package repository

import (
	"github.com/Priyanka/todoApi/internal/task/model"
	"gorm.io/gorm"
)

type TaskRepository interface {
	CreateTask(task *model.Task) error
	GetAllTasks() ([]model.Task, error)
	UpdateTask(id uint, task *model.Task) error
	DeleteTask(id uint) error
	GetTaskById(id uint) (*model.Task, error)
}

type mysqlRepo struct {
	db *gorm.DB
}

func NewTaskRepository(DB *gorm.DB) TaskRepository {
	return &mysqlRepo{db: DB}
}

func (repo *mysqlRepo) CreateTask(task *model.Task) error {

	result := repo.db.Create(task)
	return result.Error

}
func (repo *mysqlRepo) GetAllTasks() ([]model.Task, error) {
	var tasks []model.Task

	if err := repo.db.Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}
func (repo *mysqlRepo) UpdateTask(id uint, task *model.Task) error {

	return repo.db.Model(&model.Task{}).Where("id=?", id).Updates(task).Error

}

func (repo *mysqlRepo) DeleteTask(id uint) error {

	result := repo.db.Delete(&model.Task{}, id)

	return result.Error

}
func (repo *mysqlRepo) GetTaskById(id uint) (*model.Task, error) {
	var tasks model.Task
	result := repo.db.First(&tasks, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tasks, nil

}
