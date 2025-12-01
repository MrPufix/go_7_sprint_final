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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"
	cityCafeCount := len(cafeList[city])

	requests := []int{0, 1, 2, 100}

	for _, count := range requests {
		reqTarget := fmt.Sprintf("/cafe?count=%d&city=%s", count, city)
		want := min(count, cityCafeCount)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqTarget, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code, "При count = %d ожидался код статуса %s(%d), но получен %s(%d)",
			count, http.StatusText(http.StatusOK), http.StatusOK, http.StatusText(response.Code), response.Code)

		resp := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		respCount := len(resp)
		if respCount == 1 && resp[0] == "" {
			respCount = 0
		}

		assert.Equal(t, want, respCount, "Для count = %d ожидалось значение %d, но получено %d", count, want, respCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, v := range requests {
		reqTarget := fmt.Sprintf("/cafe?search=%s&city=%s", v.search, city)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqTarget, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code, "При search = %s ожидался код статуса %s(%d), но получен %s(%d)",
			v.search, http.StatusText(http.StatusOK), http.StatusOK, http.StatusText(response.Code), response.Code)

		resp := strings.ToLower(strings.TrimSpace(response.Body.String()))
		respList := strings.Split(resp, ",")
		respCount := len(respList)
		if respCount == 1 && respList[0] == "" {
			respList = []string{}
			respCount = 0
		}

		for _, cafe := range respList {
			assert.True(t, strings.Contains(cafe, v.search), "Ожидалось, что \"%s\" будет содержать \"%s\"", cafe, v.search)
		}

		assert.Equal(t, v.wantCount, respCount, "Для search = %s ожидалось значение %d, но получено %d", v.search, v.wantCount, respCount)
	}
}
