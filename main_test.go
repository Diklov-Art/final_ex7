package main

import (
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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	totalCafes := len(cafeList[city])

	requests := []struct {
		count    int
		want     int
		name     string
	}{
		{
			name:  "count=0 should return 0 cafes",
			count: 0,
			want:  0,
		},
		{
			name:  "count=1 should return 1 cafe",
			count: 1,
			want:  1,
		},
		{
			name:  "count=2 should return 2 cafes",
			count: 2,
			want:  2,
		},
		{
			name:  "count=100 should return all cafes (min with total)",
			count: 100,
			want:  totalCafes,
		},
	}

	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/cafe?city=moscow&count="+string(rune(tc.count)), nil)
			
			// Используем strconv.Itoa для правильного преобразования числа в строку
			req = httptest.NewRequest("GET", "/cafe?city=moscow&count="+string(rune(tc.count)), nil)
			
			req = httptest.NewRequest("GET", "/cafe?city=moscow&count="+strconv.Itoa(tc.count), nil)
			
			handler.ServeHTTP(response, req)

			// Проверяем, что запрос выполнен успешно
			require.Equal(t, http.StatusOK, response.Code)

			// Получаем тело ответа и удаляем лишние пробелы
			body := strings.TrimSpace(response.Body.String())
			
			// Если ожидаем 0 кафе, тело должно быть пустым
			if tc.want == 0 {
				assert.Empty(t, body)
				return
			}

			// Разбиваем строку на слайс
			cafes := strings.Split(body, ",")
			
			
			assert.Equal(t, tc.want, len(cafes))
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
		name      string
	}{
		{
			name:      "search for 'фасоль' should return 0 cafes",
			search:    "фасоль",
			wantCount: 0,
		},
		{
			name:      "search for 'кофе' should return 2 cafes",
			search:    "кофе",
			wantCount: 2,
		},
		{
			name:      "search for 'вилка' should return 1 cafe",
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+tc.search, nil)
			
			handler.ServeHTTP(response, req)

			// Проверяем, что запрос выполнен успешно
			require.Equal(t, http.StatusOK, response.Code)

			// Получаем тело ответа и удаляем лишние пробелы
			body := strings.TrimSpace(response.Body.String())
			
			// Если ожидаем 0 кафе, тело должно быть пустым
			if tc.wantCount == 0 {
				assert.Empty(t, body)
				return
			}

			// Разбиваем строку на слайс
			cafes := strings.Split(body, ",")
			
			
			assert.Equal(t, tc.wantCount, len(cafes))
			
			// Проверяем, что каждое найденное кафе содержит искомую подстроку
			searchLower := strings.ToLower(tc.search)
			for _, cafe := range cafes {
				assert.Contains(t, strings.ToLower(cafe), searchLower)
			}
		})
	}
}
