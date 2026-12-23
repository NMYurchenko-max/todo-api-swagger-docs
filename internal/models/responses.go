package models

// UsersResponse — ответ на запрос списка пользователей.
type UsersResponse struct {
	// Признак успешного выполнения операции
	Success bool `json:"success" example:"true"`
	// Список пользователей; пустой массив, если пользователей ещё нет
	Data []User `json:"data"`
}

// UserResponse — ответ на запрос одного пользователя.
type UserResponse struct {
	// Признак успешного выполнения операции
	Success bool `json:"success" example:"true"`
	// Данные пользователя
	Data User `json:"data"`
}

// TodosResponse — ответ на запрос списка задач.
type TodosResponse struct {
	// Признак успешного выполнения операции
	Success bool `json:"success" example:"true"`
	// Список задач; пустой массив, если задач ещё нет
	Data []Todo `json:"data"`
}

// TodoResponse — ответ на запрос одной задачи.
type TodoResponse struct {
	// Признак успешного выполнения операции
	Success bool `json:"success" example:"true"`
	// Данные задачи
	Data Todo `json:"data"`
}
