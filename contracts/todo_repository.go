package contracts

import (
	"todo/models"

	"gorm.io/gorm"
)

type TodoRepository interface {
	GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error)
	CreateTodoTx(tx *gorm.DB, todo *models.Todo) error
	GetTodoByID(id, userId uint) (*models.Todo, error)
	UpdateTodo(todo *models.Todo) error
	DeleteTodo(id, uid uint) error
}
