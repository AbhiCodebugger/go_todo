package services

import (
	"strings"
	"todo/contracts"
	internalerror "todo/internal_error"
	"todo/models"
)

type TodoService struct {
	repo contracts.TodoRepository
}

func NewTodoService(
	repo contracts.TodoRepository) *TodoService {
	return &TodoService{
		repo: repo,
	}
}

func (s *TodoService) GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error) {
	return s.repo.GetTodos(userId, page, limit)
}

func (s *TodoService) CreateTodo(title string, description string, userId uint) (*models.Todo, error) {

	if strings.TrimSpace(title) == "" {
		return nil, internalerror.ErrInvalidTodoTitle
	}
	todo := &models.Todo{
		Title:       title,
		Description: description,
		Completed:   false,
		Favourite:   false,
		UserId:      userId,
	}

	err := s.repo.CreateTodo(todo)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) GetTodoByID(id, userId uint) (*models.Todo, error) {

	todo, err := s.repo.GetTodoByID(id, userId)
	if err != nil {
		return nil, internalerror.ErrTodoNotFound
	}
	return todo, nil
}

func (s *TodoService) UpdateTodo(id uint, title string, description string, completed bool, favourite bool, uid uint) (*models.Todo, error) {

	todo, err := s.repo.GetTodoByID(id, uid)
	if err != nil {
		return nil, err
	}
	todo.Title = title
	todo.Description = description
	todo.Completed = completed
	todo.Favourite = favourite

	err = s.repo.UpdateTodo(todo) // "=" It means error already exist | ":=" means declare and assign error
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) DeleteTodo(id, uid uint) error {
	_, err := s.repo.GetTodoByID(id, uid)
	if err != nil {
		return err
	}
	return s.repo.DeleteTodo(id, uid)
}
