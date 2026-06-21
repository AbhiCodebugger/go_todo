package internalerror

var ErrTodoNotFound = &AppError{
	Code:    "TODO_NOT_FOUND",
	Message: "todo not found",
	Status:  404,
}
var ErrInvalidTodoTitle = &AppError{
	Code:    "INVALID_TODO_TITLE",
	Message: "title is required",
	Status:  400,
}

var ErrInternalServerError = &AppError{
	Code:    "INTERNAL_SERVER_ERROR",
	Message: "failed to create todo",
	Status:  501,
}
