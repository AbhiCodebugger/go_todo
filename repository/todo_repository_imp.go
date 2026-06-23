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

func (r *TodoRepositoryImp) GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error) {
	var todos []models.Todo
	var total int64

	offset := (page - 1) * limit

	err := r.db.Model(&models.Todo{}).Where("user_id = ?", userId).Count(&total).Error

	if err != nil {
		return nil, 0, err
	}

	err = r.db.Where("user_id = ?", userId).Limit(limit).Offset(offset).Find(&todos).Error
	return todos, total, err
}

func (r *TodoRepositoryImp) CreateTodoTx(tx *gorm.DB, todo *models.Todo) error {
	return tx.Create(todo).Error
}

func (r *TodoRepositoryImp) GetTodoByID(id, uid uint) (*models.Todo, error) {
	var todo models.Todo
	err := r.db.
		Preload("User").
		Where("id = ? AND user_id = ?", id, uid).
		First(&todo, id).Error
	return &todo, err
}

func (r *TodoRepositoryImp) UpdateTodo(todo *models.Todo) error {
	return r.db.Save(todo).Error
}

func (r *TodoRepositoryImp) DeleteTodo(id, uid uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, uid).Delete(&models.Todo{}, id).Error
}
