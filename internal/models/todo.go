package models

import "time"

// Todo — задача пользователя.
type Todo struct {
	// Уникальный идентификатор задачи, назначается сервером
	ID int `json:"id" example:"1"`
	// Идентификатор пользователя-владельца задачи
	UserID int `json:"user_id" example:"1"`
	// Краткое название задачи, до 200 символов
	Title string `json:"title" example:"Подготовить отчёт"`
	// Подробное описание задачи, до 1000 символов
	Description string `json:"description" example:"Свести цифры за квартал и проверить расхождения"`
	// Признак выполнения задачи
	Done bool `json:"done" example:"false"`
	// Дата и время создания задачи в формате RFC 3339
	CreatedAt time.Time `json:"created_at" format:"date-time" example:"2026-12-23T10:00:00Z"`
	// Дата и время последнего изменения задачи в формате RFC 3339
	UpdatedAt time.Time `json:"updated_at" format:"date-time" example:"2026-12-23T10:05:00Z"`
}

// CreateTodoRequest — тело запроса на создание задачи.
type CreateTodoRequest struct {
	// Идентификатор пользователя-владельца задачи, обязательное поле
	UserID int `json:"user_id" validate:"required" example:"1"`
	// Название задачи, обязательное поле, до 200 символов
	Title string `json:"title" validate:"required,max=200" example:"Подготовить отчёт"`
	// Описание задачи, необязательное поле, до 1000 символов
	Description string `json:"description" validate:"max=1000" example:"Свести цифры за квартал"`
	// Признак выполнения задачи, по умолчанию false
	Done bool `json:"done" example:"false"`
}

// UpdateTodoRequest — тело запроса на обновление задачи.
// Передаются только те поля, которые нужно изменить: отсутствующие остаются как были.
type UpdateTodoRequest struct {
	// Новое название задачи, до 200 символов
	Title *string `json:"title" validate:"omitempty,max=200" example:"Подготовить отчёт к пятнице"`
	// Новое описание задачи, до 1000 символов
	Description *string `json:"description" validate:"omitempty,max=1000" example:"Свести цифры за квартал и отправить в бухгалтерию"`
	// Новый признак выполнения задачи
	Done *bool `json:"done" example:"true"`
}
