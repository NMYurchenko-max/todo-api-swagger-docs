package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"api-doc-example/internal/handlers"
)

// swaggerSpec — минимальная часть спецификации, нужная для сверки с роутером.
type swaggerSpec struct {
	BasePath string                            `json:"basePath"`
	Paths    map[string]map[string]json.RawMessage `json:"paths"`
}

// TestSpecMatchesRouter — контроль актуальности спецификации: набор операций в docs/swagger.json
// должен совпадать с набором маршрутов, которые реально регистрирует роутер.
// Тест падает, если появился эндпоинт без аннотаций или аннотация осталась от удалённого маршрута.
func TestSpecMatchesRouter(t *testing.T) {
	var spec swaggerSpec
	if err := json.Unmarshal(swaggerJSON, &spec); err != nil {
		t.Fatalf("не разбирается swagger.json: %v", err)
	}
	if spec.BasePath == "" {
		t.Fatal("в спецификации не задан basePath")
	}

	documented := make(map[string]bool, len(spec.Paths))
	for path, ops := range spec.Paths {
		for method := range ops {
			documented[strings.ToLower(method)+" "+path] = true
		}
	}

	router, ok := newRouter(handlers.NewUserHandler(), handlers.NewTodoHandler()).(*chi.Mux)
	if !ok {
		t.Fatal("newRouter вернул не *chi.Mux")
	}

	actual := map[string]bool{}
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !strings.HasPrefix(route, spec.BasePath) {
			return nil
		}
		path := strings.TrimPrefix(route, spec.BasePath)
		if path == "" {
			path = "/"
		}
		if len(path) > 1 {
			path = strings.TrimSuffix(path, "/")
		}
		if strings.HasSuffix(path, "/*") {
			return nil // служебная запись точки монтирования
		}
		actual[strings.ToLower(method)+" "+path] = true
		return nil
	})
	if err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}

	var notDocumented, stale []string
	for key := range actual {
		if !documented[key] {
			notDocumented = append(notDocumented, key)
		}
	}
	for key := range documented {
		if !actual[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(notDocumented)
	sort.Strings(stale)

	if len(notDocumented) > 0 {
		t.Errorf("маршруты без документации: %v", notDocumented)
	}
	if len(stale) > 0 {
		t.Errorf("в спецификации есть операции, которых нет в роутере: %v", stale)
	}
	if t.Failed() {
		t.Logf("маршруты роутера: %v", keys(actual))
		t.Logf("операции в спецификации: %v", keys(documented))
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
