package main

import (
	_ "embed"
	"log"
	"net/http"

	"api-doc-example/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// swaggerJSON — спецификация, встроенная в бинарник при сборке.
// Так документация не зависит от рабочего каталога, из которого запускают сервис.
//
//go:embed docs/swagger.json
var swaggerJSON []byte

// @title           Todo API
// @version         1.0.0
// @description     REST API для управления пользователями и задачами (учебный проект курса «Нейросети для разработчиков»).
// @description     Данные хранятся в памяти процесса и теряются при перезапуске сервиса; аутентификации нет.
// @description     Ответы при успехе приходят в конверте success/data, при ошибке — в формате error/message.
// @description     Ограничения полей в схемах (required, maxLength, format email) — это требования к входным данным,
// @description     а не проверки сервера: текущая версия обработчиков принимает значения как есть.
// @contact.name    Нина Юрченко
// @contact.url     https://github.com/NMYurchenko-max
// @license.name    MIT
// @host            localhost:8080
// @schemes         http
// @BasePath        /api/v1
func main() {
	log.Println("Сервер запущен на http://localhost:8080")
	log.Println("Swagger UI доступен по адресу: http://localhost:8080/swagger/")

	if err := http.ListenAndServe(":8080", newRouter(handlers.NewUserHandler(), handlers.NewTodoHandler())); err != nil {
		log.Fatal(err)
	}
}

// newRouter собирает маршруты API и раздачу документации.
// Вынесено из main, чтобы тесты проверяли тот же роутер, что работает в бою.
func newRouter(userHandler *handlers.UserHandler, todoHandler *handlers.TodoHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	usersRouter := chi.NewRouter()
	usersRouter.Get("/", userHandler.ListUsers)
	usersRouter.Get("/{id}", userHandler.GetUser)
	usersRouter.Post("/", userHandler.CreateUser)
	usersRouter.Put("/{id}", userHandler.UpdateUser)
	usersRouter.Delete("/{id}", userHandler.DeleteUser)
	r.Mount("/api/v1/users", usersRouter)

	todosRouter := chi.NewRouter()
	todosRouter.Get("/", todoHandler.ListTodos)
	todosRouter.Get("/{id}", todoHandler.GetTodo)
	todosRouter.Post("/", todoHandler.CreateTodo)
	todosRouter.Put("/{id}", todoHandler.UpdateTodo)
	todosRouter.Delete("/{id}", todoHandler.DeleteTodo)
	r.Mount("/api/v1/todos", todosRouter)

	r.Mount("/swagger", httpSwagger.Handler(httpSwagger.URL("/docs/swagger.json")))
	r.Get("/docs/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if _, err := w.Write(swaggerJSON); err != nil {
			log.Printf("не удалось отдать swagger.json: %v", err)
		}
	})

	return r
}
