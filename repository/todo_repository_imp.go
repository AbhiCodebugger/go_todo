package repository

import (
	"todo/contracts"
	"todo/models"

	"gorm.io/gorm"
)

type TodoRepositoryImp struct {
	db *gorm.DB
}

// compile-time interface check
var _ contracts.TodoRepository = (*TodoRepositoryImp)(nil)

func NewTodoRepository(db *gorm.DB) *TodoRepositoryImp {
	return &TodoRepositoryImp{
		db: db,
	}
}

func (r *TodoRepositoryImp) GetTodos(userId uint) ([]models.Todo, error) {
	var todos []models.Todo

	err := r.db.Where("user_id = ?", userId).Find(&todos).Error
	return todos, err
}

func (r *TodoRepositoryImp) CreateTodo(todo *models.Todo) error {
	return r.db.Create(todo).Error
}

func (r *TodoRepositoryImp) GetTodoByID(id, uid uint) (*models.Todo, error) {
	var todo models.Todo
	err := r.db.Where("id = ? AND user_id = ?", id, uid).First(&todo, id).Error
	return &todo, err
}

func (r *TodoRepositoryImp) UpdateTodo(todo *models.Todo) error {
	return r.db.Save(todo).Error
}

func (r *TodoRepositoryImp) DeleteTodo(id, uid uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, uid).Delete(&models.Todo{}, id).Error
}
