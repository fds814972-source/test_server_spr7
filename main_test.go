package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
	city := "moscow"
	expQuantity := min(100, len(cafeList[city]))
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, expQuantity},
	}
	for _, item := range requests {
		url := "/cafe?city=" + city + "&count=" + strconv.Itoa(item.count)
		req := httptest.NewRequest("GET", url, nil)
		rr := httptest.NewRecorder()

		//вызов хендлера с проверкой статуса
		mainHandle(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rr.Code)
		}

		body := strings.TrimSpace(rr.Body.String())
		brokenLine := strings.Split(body, ",")
		lenBrokenLine := len(brokenLine)

		//проверка пустой строки
		if body == "" {
			lenBrokenLine = 0
		}

		if lenBrokenLine != item.want {
			t.Errorf("count=%d: lenBrokenLine %d, want %d", item.count, lenBrokenLine, item.want)
		}

	}
}

func TestCafeSearch(t *testing.T) {
	city := "moscow"
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, item := range requests {
		url := "/cafe?city=" + city + "&search=" + item.search
		req := httptest.NewRequest("GET", url, nil)
		rr := httptest.NewRecorder()

		//вызов хендлера с проверкой статуса
		mainHandle(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rr.Code)
		}

		body := strings.TrimSpace(rr.Body.String())
		brokenLine := strings.Split(body, ",")
		lenBrokenLine := len(brokenLine)

		//проверка пустой строки
		if body == "" {
			lenBrokenLine = 0
		}
		if lenBrokenLine != item.wantCount {
			t.Errorf("search=%s: lenBrokenLine %d, wantCount %d", item.search, lenBrokenLine, item.wantCount)
		}

		if lenBrokenLine > 0 {
			for _, name := range brokenLine {
				if strings.Contains(strings.ToLower(name), strings.ToLower(item.search)) == false {
					t.Errorf("кафе %q не содержит %q", name, item.search)
				}
			}
		}
	}
}
