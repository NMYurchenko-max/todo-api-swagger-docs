package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"api-doc-example/internal/models"
)

type TodoHandler struct {
	mu     sync.RWMutex
	todos  map[int]models.Todo
	nextID int
}

func NewTodoHandler() *TodoHandler {
	return &TodoHandler{
		todos:  make(map[int]models.Todo),
		nextID: 1,
	}
}

// ListTodos godoc
// @Summary      Список задач
// @Description  Возвращает все задачи, созданные с момента запуска сервиса.
// @Description  Данные хранятся в памяти процесса: после перезапуска список пуст.
// @Tags         todos
// @Produce      json
// @Success      200 {object} models.TodosResponse "Список задач (может быть пустым)"
// @Router       /todos [get]
func (h *TodoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var todos []models.Todo
	for _, todo := range h.todos {
		todos = append(todos, todo)
	}

	if todos == nil {
		todos = []models.Todo{}
	}

	writeJSON(w, http.StatusOK, models.TodosResponse{
		Success: true,
		Data:    todos,
	})
}

// GetTodo godoc
// @Summary      Задача по идентификатору
// @Description  Возвращает одну задачу по её идентификатору.
// @Tags         todos
// @Produce      json
// @Param        id path int true "Идентификатор задачи" example(1)
// @Success      200 {object} models.TodoResponse "Задача найдена"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом"
// @Failure      404 {object} models.ErrorResponse "Задача с таким идентификатором не найдена"
// @Router       /todos/{id} [get]
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.RLock()
	todo, exists := h.todos[id]
	h.mu.RUnlock()

	if !exists {
		writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}

	writeJSON(w, http.StatusOK, models.TodoResponse{
		Success: true,
		Data:    todo,
	})
}

// CreateTodo godoc
// @Summary      Создать задачу
// @Description  Создаёт задачу и возвращает её вместе с назначенным сервером идентификатором.
// @Description  Поле user_id сохраняется как есть: существование пользователя с таким идентификатором не проверяется.
// @Description  Ограничения полей (обязательность, длина) указаны как требования к данным: сервер их не проверяет.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        request body models.CreateTodoRequest true "Данные новой задачи"
// @Success      201 {object} models.TodoResponse "Задача создана"
// @Failure      400 {object} models.ErrorResponse "Тело запроса не является корректным JSON"
// @Router       /todos [post]
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Невалидный запрос")
		return
	}

	h.mu.Lock()
	todo := models.Todo{
		ID:          h.nextID,
		UserID:      req.UserID,
		Title:       req.Title,
		Description: req.Description,
		Done:        req.Done,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	h.todos[h.nextID] = todo
	h.nextID++
	h.mu.Unlock()

	log.Printf("Создана новая задача: %+v", todo)

	writeJSON(w, http.StatusCreated, models.TodoResponse{
		Success: true,
		Data:    todo,
	})
}

// UpdateTodo godoc
// @Summary      Обновить задачу
// @Description  Обновляет переданные поля задачи. Поля, которых нет в теле запроса, остаются без изменений.
// @Description  Дата изменения updated_at обновляется всегда.
// @Description  Ограничения полей (длина) указаны как требования к данным: сервер их не проверяет.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id      path int                       true "Идентификатор задачи" example(1)
// @Param        request body models.UpdateTodoRequest  true "Поля, которые нужно изменить"
// @Success      200 {object} models.TodoResponse "Задача обновлена"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом или тело запроса не является корректным JSON"
// @Failure      404 {object} models.ErrorResponse "Задача с таким идентификатором не найдена"
// @Router       /todos/{id} [put]
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	var req models.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Невалидный запрос")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	todo, exists := h.todos[id]
	if !exists {
		writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Done != nil {
		todo.Done = *req.Done
	}
	todo.UpdatedAt = time.Now()

	h.todos[id] = todo

	writeJSON(w, http.StatusOK, models.TodoResponse{
		Success: true,
		Data:    todo,
	})
}

// DeleteTodo godoc
// @Summary      Удалить задачу
// @Description  Удаляет задачу по идентификатору. При успехе возвращает 204 без тела ответа.
// @Tags         todos
// @Produce      json
// @Param        id path int true "Идентификатор задачи" example(1)
// @Success      204 "Задача удалена, тело ответа пустое"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом"
// @Failure      404 {object} models.ErrorResponse "Задача с таким идентификатором не найдена"
// @Router       /todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.todos[id]; !exists {
		writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}

	delete(h.todos, id)

	w.WriteHeader(http.StatusNoContent)
}
