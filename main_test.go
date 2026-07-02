package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	// Создаем тестовый сервер
	server := httptest.NewServer(http.HandlerFunc(mainHandle))
	defer server.Close()

	// Город для теста
	city := "moscow"
	totalCafes := len(cafeList[city])

	// Тестовая таблица: count → ожидаемое количество
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, totalCafes)},
	}

	// Проходим по всем тестовым случаям
	for _, tt := range requests {
		// Формируем URL
		url := server.URL + "/cafe?city=" + city + "&count=" + strconv.Itoa(tt.count)

		// Отправляем запрос
		resp, err := http.Get(url)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Проверяем статус ответа
		require.Equal(t, http.StatusOK, resp.StatusCode)

		// Читаем тело ответа
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		// Удаляем лишние символы и разбиваем по запятым
		trimmedBody := strings.TrimSpace(string(body))
		cafes := strings.Split(trimmedBody, ",")

		// Обрабатываем пустой ответ
		got := len(cafes)
		if got == 1 && cafes[0] == "" {
			got = 0
		}

		// Проверяем количество кафе
		assert.Equal(t, tt.want, got,
			"для count=%d ожидалось %d кафе, получено %d",
			tt.count, tt.want, got)
	}
}

func TestCafeSearch(t *testing.T) {
	// Создаем тестовый сервер
	server := httptest.NewServer(http.HandlerFunc(mainHandle))
	defer server.Close()

	// Город для поиска (строго по заданию - Москва)
	city := "moscow"

	// Тестовая таблица: что ищем и сколько ожидаем
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	// Проходим по всем тестовым случаям
	for _, tt := range requests {
		// Формируем URL
		url := server.URL + "/cafe?city=" + city + "&search=" + tt.search

		// Отправляем запрос
		resp, err := http.Get(url)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Проверяем статус ответа
		require.Equal(t, http.StatusOK, resp.StatusCode)

		// Читаем тело ответа
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		// Удаляем лишние символы и разбиваем по запятым
		trimmedBody := strings.TrimSpace(string(body))
		cafes := strings.Split(trimmedBody, ",")

		// Обрабатываем пустой ответ
		if len(cafes) == 1 && cafes[0] == "" {
			cafes = []string{}
		}

		// Проверяем количество найденных кафе
		assert.Equal(t, tt.wantCount, len(cafes),
			"поиск по '%s' должен вернуть %d кафе", tt.search, tt.wantCount)

		// Проверяем, что каждое кафе содержит искомую подстроку
		if tt.wantCount > 0 {
			searchLower := strings.ToLower(tt.search)
			for _, cafe := range cafes {
				assert.Contains(t, strings.ToLower(cafe), searchLower,
					"кафе '%s' должно содержать '%s'", cafe, tt.search)
			}
		}
	}
}
