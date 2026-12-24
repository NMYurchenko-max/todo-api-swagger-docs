package models

import "time"

// User — пользователь сервиса.
type User struct {
	// Уникальный идентификатор пользователя, назначается сервером
	ID int `json:"id" example:"1"`
	// Адрес электронной почты пользователя
	Email string `json:"email" format:"email" example:"ivan.petrov@example.com"`
	// Имя пользователя, до 100 символов
	Name string `json:"name" example:"Иван Петров"`
	// Дата и время создания записи в формате RFC 3339
	CreatedAt time.Time `json:"created_at" format:"date-time" example:"2026-12-23T10:00:00Z"`
}

// CreateUserRequest — тело запроса на создание пользователя.
type CreateUserRequest struct {
	// Адрес электронной почты, обязательное поле, должен быть валидным email
	Email string `json:"email" validate:"required,email" format:"email" example:"ivan.petrov@example.com"`
	// Имя пользователя, обязательное поле, до 100 символов
	Name string `json:"name" validate:"required,max=100" example:"Иван Петров"`
}

// UpdateUserRequest — тело запроса на обновление пользователя.
// Передаются только те поля, которые нужно изменить: отсутствующие остаются как были.
type UpdateUserRequest struct {
	// Новый адрес электронной почты, должен быть валидным email
	Email *string `json:"email" validate:"omitempty,email" format:"email" example:"ivan.petrov@example.org"`
	// Новое имя пользователя, до 100 символов
	Name *string `json:"name" validate:"omitempty,max=100" example:"Иван Петров-Сидоров"`
}

// ErrorResponse — единый формат ответа при ошибке.
// Конкретные значения зависят от операции: код ошибки и текст описаны в разделе Responses
// у каждого эндпоинта.
type ErrorResponse struct {
	// Машинный код ошибки: bad_request, not_found
	Error string `json:"error"`
	// Текст ошибки для человека
	Message string `json:"message"`
}

// SuccessResponse — общий конверт успешного ответа.
// В конкретных операциях поле data имеет определённый тип: см. UsersResponse,
// UserResponse, TodosResponse, TodoResponse.
type SuccessResponse struct {
	// Признак успешного выполнения операции
	Success bool `json:"success" example:"true"`
	// Полезная нагрузка ответа
	Data interface{} `json:"data,omitempty"`
}
