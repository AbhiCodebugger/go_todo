package dto

import "todo/models"

func ToTodoResponse(todo *models.Todo) TodoResponse {
	return TodoResponse{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		Completed:   todo.Completed,
		Favourite:   todo.Favourite,
	}
}

func ToTodoResponses(todos []models.Todo) []TodoResponse {
	responses := make([]TodoResponse, 0, len(todos))

	for _, todo := range todos {
		responses = append(responses, ToTodoResponse(&todo))
	}
	return responses
}
