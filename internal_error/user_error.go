package internalerror

var ErrInvalidName = &AppError{
	Code:    "INVALID_NAME",
	Message: "name is required",
	Status:  400,
}

var ErrInvalidEmail = &AppError{
	Code:    "INVALID_EMAIL",
	Message: "email is required",
	Status:  400,
}

var ErrInvalidPassword = &AppError{
	Code:    "INVALID_PASSWORD",
	Message: "password is required",
	Status:  400,
}

var ErrEmailAlreadyExists = &AppError{
	Code:    "EMAIL_ALREADY_EXISTS",
	Message: "email already exists",
	Status:  409,
}

var ErrInvalidCredentials = &AppError{
	Code:    "INVALID_CREDENTIALS",
	Message: "invalid email or password",
	Status:  401,
}

var ErrUnauthorized = &AppError{
	Code:    "UNAUTHORIZED",
	Message: "unauthorized",
	Status:  401,
}
