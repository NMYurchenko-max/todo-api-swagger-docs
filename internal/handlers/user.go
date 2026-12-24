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

type UserHandler struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

// ListUsers godoc
// @Summary      Список пользователей
// @Description  Возвращает всех пользователей, созданных с момента запуска сервиса.
// @Description  Данные хранятся в памяти процесса: после перезапуска список пуст.
// @Tags         users
// @Produce      json
// @Success      200 {object} models.UsersResponse "Список пользователей (может быть пустым)"
// @Router       /users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var users []models.User
	for _, user := range h.users {
		users = append(users, user)
	}

	if users == nil {
		users = []models.User{}
	}

	writeJSON(w, http.StatusOK, models.UsersResponse{
		Success: true,
		Data:    users,
	})
}

// GetUser godoc
// @Summary      Пользователь по идентификатору
// @Description  Возвращает одного пользователя по его идентификатору.
// @Tags         users
// @Produce      json
// @Param        id path int true "Идентификатор пользователя" example(1)
// @Success      200 {object} models.UserResponse "Пользователь найден"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом"
// @Failure      404 {object} models.ErrorResponse "Пользователь с таким идентификатором не найден"
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.RLock()
	user, exists := h.users[id]
	h.mu.RUnlock()

	if !exists {
		writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}

	writeJSON(w, http.StatusOK, models.UserResponse{
		Success: true,
		Data:    user,
	})
}

// CreateUser godoc
// @Summary      Создать пользователя
// @Description  Создаёт пользователя и возвращает его вместе с назначенным сервером идентификатором.
// @Description  Ограничения полей (обязательность, формат email, длина) указаны как требования
// @Description  к данным: сервер их не проверяет и принимает любые значения.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request body models.CreateUserRequest true "Данные нового пользователя"
// @Success      201 {object} models.UserResponse "Пользователь создан"
// @Failure      400 {object} models.ErrorResponse "Тело запроса не является корректным JSON"
// @Router       /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Невалидный запрос")
		return
	}

	h.mu.Lock()
	user := models.User{
		ID:        h.nextID,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now(),
	}
	h.users[h.nextID] = user
	h.nextID++
	h.mu.Unlock()

	log.Printf("Создан новый пользователь: %+v", user)

	writeJSON(w, http.StatusCreated, models.UserResponse{
		Success: true,
		Data:    user,
	})
}

// UpdateUser godoc
// @Summary      Обновить пользователя
// @Description  Обновляет переданные поля пользователя. Поля, которых нет в теле запроса, остаются без изменений.
// @Description  Ограничения полей (обязательность, формат email, длина) указаны как требования
// @Description  к данным: сервер их не проверяет и принимает любые значения.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id      path int                       true "Идентификатор пользователя" example(1)
// @Param        request body models.UpdateUserRequest  true "Поля, которые нужно изменить"
// @Success      200 {object} models.UserResponse "Пользователь обновлён"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом или тело запроса не является корректным JSON"
// @Failure      404 {object} models.ErrorResponse "Пользователь с таким идентификатором не найден"
// @Router       /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Невалидный запрос")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	user, exists := h.users[id]
	if !exists {
		writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Name != nil {
		user.Name = *req.Name
	}

	h.users[id] = user

	writeJSON(w, http.StatusOK, models.UserResponse{
		Success: true,
		Data:    user,
	})
}

// DeleteUser godoc
// @Summary      Удалить пользователя
// @Description  Удаляет пользователя по идентификатору. При успехе возвращает 204 без тела ответа.
// @Tags         users
// @Produce      json
// @Param        id path int true "Идентификатор пользователя" example(1)
// @Success      204 "Пользователь удалён, тело ответа пустое"
// @Failure      400 {object} models.ErrorResponse "Идентификатор не является числом"
// @Failure      404 {object} models.ErrorResponse "Пользователь с таким идентификатором не найден"
// @Router       /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.users[id]; !exists {
		writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}

	delete(h.users, id)

	w.WriteHeader(http.StatusNoContent)
}
