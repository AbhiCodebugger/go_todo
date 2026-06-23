package services

// import (
// 	"testing"
// 	"todo/contracts"
// 	"todo/models"

// 	"gorm.io/gorm"
// )

// type MockTodoRepository struct{}

// var _ contracts.TodoRepository = (*MockTodoRepository)(nil)

// func (m *MockTodoRepository) GetTodos(userId uint, page, limit int) ([]models.Todo, int64, error) {
// 	return []models.Todo{
// 		{
// 			Title:     "Learning Testing",
// 			Completed: true,
// 			Favourite: false,
// 		},
// 		{
// 			Title:     "Learning Go",
// 			Completed: false,
// 			Favourite: true,
// 		},
// 	}, 0, nil
// }
// func (m *MockTodoRepository) GetTodoByID(id, uid uint) (*models.Todo, error) {
// 	return &models.Todo{
// 		Model: gorm.Model{
// 			ID: id,
// 		},
// 		Title:     "Learning Testing",
// 		Completed: true,
// 		Favourite: false,
// 		UserID:    uid,
// 	}, nil
// }

// func (m *MockTodoRepository) CreateTodo(todo *models.Todo) error {
// 	return nil
// }
// func (m *MockTodoRepository) CreateTx(tx *gorm.DB, todo *models.Todo) error {
// 	return nil
// }

// func (m *MockTodoRepository) DeleteTodo(id, uid uint) error {
// 	return nil
// }
// func (m *MockTodoRepository) UpdateTodo(todo *models.Todo) error {
// 	return nil
// }

// func TestGetTodos(t *testing.T) {
// 	mockRepo := &MockTodoRepository{}
// 	service := NewTodoService(mockRepo)

// 	todos, total, err := service.GetTodos(1, 1, 10)

// 	if err != nil {
// 		t.Fatalf("expected nil error, got %v", err)
// 	}
// 	if len(todos) != 2 {
// 		t.Fatalf("expected 2 todos, got: %d", total)
// 	}
// 	if todos[0].Title != "Learning Testing" {
// 		t.Fatalf("expected Learning Testing, got %s", todos[0].Title)
// 	}
// }
