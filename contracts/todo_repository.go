package contracts

import "todo/models"

type TodoRepository interface {
	GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error)
	CreateTodo(todo *models.Todo) error
	GetTodoByID(id, userId uint) (*models.Todo, error)
	UpdateTodo(todo *models.Todo) error
	DeleteTodo(id, uid uint) error
}
