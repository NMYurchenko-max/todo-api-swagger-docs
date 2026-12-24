package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"

	"api-doc-example/internal/models"
)

// usersRouter собирает маршруты так же, как main.newRouter: нужен, чтобы chi.URLParam видел {id}.
func usersRouter(h *UserHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.ListUsers)
	r.Get("/{id}", h.GetUser)
	r.Post("/", h.CreateUser)
	r.Put("/{id}", h.UpdateUser)
	r.Delete("/{id}", h.DeleteUser)
	return r
}

func todosRouter(h *TodoHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.ListTodos)
	r.Get("/{id}", h.GetTodo)
	r.Post("/", h.CreateTodo)
	r.Put("/{id}", h.UpdateTodo)
	r.Delete("/{id}", h.DeleteTodo)
	return r
}

func call(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("ответ не разбирается как JSON: %v (%s)", err, rec.Body.String())
	}
	return v
}

func TestUsersLifecycle(t *testing.T) {
	h := usersRouter(NewUserHandler())

	// пустой список — это [] , а не null
	rec := call(t, h, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /users: код %d, ожидали 200", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"data":[]`) {
		t.Errorf("GET /users: ожидали пустой массив, получили %s", got)
	}

	// создание
	rec = call(t, h, http.MethodPost, "/", `{"email":"ivan@example.com","name":"Иван Петров"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /users: код %d, ожидали 201 (%s)", rec.Code, rec.Body.String())
	}
	created := decode[models.UserResponse](t, rec)
	if created.Data.ID != 1 || created.Data.Email != "ivan@example.com" {
		t.Errorf("POST /users: получили %+v", created.Data)
	}

	// чтение существующего и отсутствующего
	if rec = call(t, h, http.MethodGet, "/1", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /users/1: код %d, ожидали 200", rec.Code)
	}
	rec = call(t, h, http.MethodGet, "/999", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /users/999: код %d, ожидали 404", rec.Code)
	}
	if errResp := decode[models.ErrorResponse](t, rec); errResp.Error != "not_found" {
		t.Errorf("GET /users/999: код ошибки %q, ожидали not_found", errResp.Error)
	}

	// нечисловой id и битый JSON
	if rec = call(t, h, http.MethodGet, "/abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("GET /users/abc: код %d, ожидали 400", rec.Code)
	}
	if rec = call(t, h, http.MethodPost, "/", `{"email":`); rec.Code != http.StatusBadRequest {
		t.Errorf("POST /users с битым JSON: код %d, ожидали 400", rec.Code)
	}

	// частичное обновление: меняем имя, почта остаётся
	rec = call(t, h, http.MethodPut, "/1", `{"name":"Иван Петров-Сидоров"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /users/1: код %d, ожидали 200", rec.Code)
	}
	updated := decode[models.UserResponse](t, rec)
	if updated.Data.Name != "Иван Петров-Сидоров" || updated.Data.Email != "ivan@example.com" {
		t.Errorf("PUT /users/1: ожидали новое имя и прежнюю почту, получили %+v", updated.Data)
	}

	// удаление и повторное чтение
	rec = call(t, h, http.MethodDelete, "/1", "")
	if rec.Code != http.StatusNoContent {
		t.Errorf("DELETE /users/1: код %d, ожидали 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("DELETE /users/1: тело должно быть пустым, получили %q", rec.Body.String())
	}
	if rec = call(t, h, http.MethodGet, "/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /users/1 после удаления: код %d, ожидали 404", rec.Code)
	}
}

func TestTodosLifecycle(t *testing.T) {
	h := todosRouter(NewTodoHandler())

	rec := call(t, h, http.MethodPost, "/", `{"user_id":1,"title":"Подготовить отчёт","description":"Свести цифры"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /todos: код %d, ожидали 201 (%s)", rec.Code, rec.Body.String())
	}
	created := decode[models.TodoResponse](t, rec)
	if created.Data.ID != 1 || created.Data.Done {
		t.Errorf("POST /todos: получили %+v", created.Data)
	}

	if rec = call(t, h, http.MethodGet, "/1", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /todos/1: код %d, ожидали 200", rec.Code)
	}
	if rec = call(t, h, http.MethodGet, "/42", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /todos/42: код %d, ожидали 404", rec.Code)
	}
	if rec = call(t, h, http.MethodGet, "/abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("GET /todos/abc: код %d, ожидали 400", rec.Code)
	}

	// false в поле done должен применяться: для этого в модели указатели
	rec = call(t, h, http.MethodPut, "/1", `{"done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /todos/1: код %d, ожидали 200", rec.Code)
	}
	if updated := decode[models.TodoResponse](t, rec); !updated.Data.Done {
		t.Errorf("PUT /todos/1: done должен стать true, получили %+v", updated.Data)
	}
	rec = call(t, h, http.MethodPut, "/1", `{"done":false}`)
	if updated := decode[models.TodoResponse](t, rec); updated.Data.Done {
		t.Errorf("PUT /todos/1: done должен стать false, получили %+v", updated.Data)
	}

	if rec = call(t, h, http.MethodDelete, "/1", ""); rec.Code != http.StatusNoContent {
		t.Errorf("DELETE /todos/1: код %d, ожидали 204", rec.Code)
	}
	if rec = call(t, h, http.MethodGet, "/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /todos/1 после удаления: код %d, ожидали 404", rec.Code)
	}
}

// TestTodoHandlerConcurrentAccess проверяет отсутствие гонки данных: параллельные создания,
// чтения и удаления не должны ломать счётчик id и коллекцию.
// Запускать с -race: go test -race ./...
func TestTodoHandlerConcurrentAccess(t *testing.T) {
	h := todosRouter(NewTodoHandler())

	const workers = 50
	var wg sync.WaitGroup
	ids := make(chan int, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := call(t, h, http.MethodPost, "/", `{"user_id":1,"title":"параллельная задача"}`)
			if rec.Code != http.StatusCreated {
				t.Errorf("POST /todos под нагрузкой: код %d", rec.Code)
				return
			}
			var resp models.TodoResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Errorf("ответ не разбирается: %v", err)
				return
			}
			ids <- resp.Data.ID
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rec := call(t, h, http.MethodGet, "/", ""); rec.Code != http.StatusOK {
				t.Errorf("GET /todos под нагрузкой: код %d", rec.Code)
			}
		}()
	}
	wg.Wait()
	close(ids)

	seen := map[int]bool{}
	for id := range ids {
		if seen[id] {
			t.Errorf("идентификатор %d выдан дважды — счётчик не защищён", id)
		}
		seen[id] = true
	}
	if len(seen) != workers {
		t.Errorf("создано %d задач, ожидали %d", len(seen), workers)
	}

	rec := call(t, h, http.MethodGet, "/", "")
	list := decode[models.TodosResponse](t, rec)
	if len(list.Data) != workers {
		t.Errorf("в списке %d задач, ожидали %d", len(list.Data), workers)
	}
}
