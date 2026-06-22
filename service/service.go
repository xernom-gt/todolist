package service

import (
	"application/dto"
	"application/models"
	"application/repository"
	"errors"
	"time"
)

type TodoService struct {
	repo *repository.TodoRepository
} 

func NewTodoService(repo *repository.TodoRepository) *TodoService{
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(req *dto.CreateTodoRequest) (*models.Todo, error) {
	if req.IsRecurring && req.ScheduleDate != nil {
		return nil, errors.New("Schedule date harus kosong jika berulang")
	}

	if !req.IsRecurring && req.ScheduleDate == nil{
		return nil, errors.New("Schedule date harus diisi jika tidak berulang")
	}

	todo := models.Todo{
		Title: req.Title,
		Description: req.Description,
		IsRecurring: req.IsRecurring,
		ScheduleTime: req.ScheduleTime,
		ScheduleDate: req.ScheduleDate,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.repo.Create(&todo)
	if err != nil {
		return nil, err 
	}

	return &todo, nil
}