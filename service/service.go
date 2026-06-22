package service

import (
	"application/dto"
	"application/models"
	"application/repository"
	"errors"
)

type TodoService struct {
	repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(req *dto.CreateTodoRequest) (*models.Todo, error) {
	if req.IsRecurring && req.ScheduleDate != nil {
		return nil, errors.New("Schedule date harus kosong jika berulang")
	}

	if !req.IsRecurring && req.ScheduleDate == nil {
		return nil, errors.New("Schedule date harus diisi jika tidak berulang")
	}

	todo := models.Todo{
		Title:        req.Title,
		Description:  req.Description,
		IsRecurring:  req.IsRecurring,
		ScheduleTime: req.ScheduleTime,
		ScheduleDate: req.ScheduleDate,
	}

	err := s.repo.Create(&todo)
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (s *TodoService) FindAll() ([]models.Todo, error) {
	return s.repo.FindAll()
}

func (s *TodoService) FindById(id uint) (*models.Todo, error) {
	return s.repo.FindById(id)
}

func (s *TodoService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *TodoService) FindToday() ([]models.Todo, error) {
	return s.repo.FindToday()
}

func (s *TodoService) Update(id uint, req *dto.UpdateTodoRequest) (*models.Todo, error) {
	todo, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}

	if req.Description != nil {
		todo.Description = *req.Description
	}

	if req.ScheduleDate != nil {
		todo.ScheduleDate = req.ScheduleDate
	}

	if req.ScheduleTime != nil {
		todo.ScheduleTime = *req.ScheduleTime
	}

	if req.IsRecurring != nil {
		todo.IsRecurring = *req.IsRecurring
	}

	if req.IsCompleted != nil {
		todo.IsCompleted = *req.IsCompleted
	}

	err = s.repo.Update(todo)
	if err != nil {
		return nil, err
	}

	return todo, nil
}
