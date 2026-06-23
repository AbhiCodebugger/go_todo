package services

import (
	"strings"
	"todo/contracts"
	internalerror "todo/internal_error"
	"todo/logger"
	"todo/models"

	"gorm.io/gorm"
)

type TodoService struct {
	repo      contracts.TodoRepository
	auditRepo contracts.AuditRepository
	db        *gorm.DB
}

func NewTodoService(
	todoRepo contracts.TodoRepository, auditRepo contracts.AuditRepository, db *gorm.DB) *TodoService {
	return &TodoService{
		repo:      todoRepo,
		auditRepo: auditRepo,
		db:        db,
	}
}

func (s *TodoService) GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error) {
	return s.repo.GetTodos(userId, page, limit)
}

func (s *TodoService) CreateTodo(title string, description string, userId uint) (*models.Todo, error) {

	if strings.TrimSpace(title) == "" {
		return nil, internalerror.ErrInvalidTodoTitle
	}
	var todo *models.Todo
	err := s.db.Transaction(func(tx *gorm.DB) error {
		todo = &models.Todo{
			Title:       title,
			Description: description,
			Completed:   false,
			Favourite:   false,
			UserID:      userId,
		}
		if err := s.repo.CreateTodoTx(tx, todo); err != nil {
			return err
		}
		auditLog := &models.AuditLog{
			UserID:  userId,
			Action:  "CREATED TODO",
			Message: "Create Todo:" + todo.Title,
		}
		if err := s.auditRepo.CreateTx(tx, auditLog); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	logger.Log.Info("Todo created", "user_id", userId, "title", title)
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
