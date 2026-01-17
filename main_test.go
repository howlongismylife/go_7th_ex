package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

// TestCafeCount проверяет поведение при разных значениях count.
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	total := len(cafeList["moscow"])

	type tc struct {
		count int
		want  int
	}

	requests := []tc{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(total, 100)},
	}

	for _, r := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", r.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		// проверка успешного выполнения запроса — require, чтобы тест прервался при ошибке
		require.Equal(t, http.StatusOK, response.Code, "count=%d: ожидаем статус 200", r.count)

		body := strings.TrimSpace(response.Body.String())
		var items []string
		if body == "" {
			items = []string{}
		} else {
			raw := strings.Split(body, ",")
			for _, s := range raw {
				items = append(items, strings.TrimSpace(s))
			}
		}

		assert.Equal(t, r.want, len(items), "count=%d: ожидаем %d элементов, получили %d (список: %v)", r.count, r.want, len(items), items)
	}
}

// TestCafeSearch проверяет поиск по подстроке в Москве (city=moscow).
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	type tc struct {
		search    string
		wantCount int
	}

	requests := []tc{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, r := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", r.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code, "search=%q: ожидаем статус 200", r.search)

		body := strings.TrimSpace(response.Body.String())
		var items []string
		if body == "" {
			items = []string{}
		} else {
			raw := strings.Split(body, ",")
			for _, s := range raw {
				items = append(items, strings.TrimSpace(s))
			}
		}

		// проверяем количество результатов
		assert.Equal(t, r.wantCount, len(items), "search=%q: ожидаем %d результатов, получили %d (список: %v)", r.search, r.wantCount, len(items), items)

		// для каждого результата проверяем, что он содержит подстроку (регистронезависимо)
		for _, it := range items {
			assert.True(t, strings.Contains(strings.ToLower(it), strings.ToLower(r.search)),
				"search=%q: название %q не содержит подстроку", r.search, it)
		}
	}
}

// небольшая вспомогательная функция min (копия из предложенного примера)
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
