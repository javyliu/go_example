package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func successHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Access granted"})
}
func Test_CookieTool(t *testing.T) {
	tests := []struct {
		name           string
		cookieName     string
		cookieValue    string
		expectedStatus int
		expectedBody   gin.H
		shouldAbout    bool
	}{
		{
			name:           "No Cookie Test",
			cookieName:     "",
			cookieValue:    "",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"error": "Forbidden with no cookie"},
			shouldAbout:    true,
		},
		{
			name:           "Incrorect Cookie value Test",
			cookieName:     "name",
			cookieValue:    "guest",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"error": "Forbidden with no cookie"},
			shouldAbout:    true,
		},
		{
			name:           "Correct Cookie Value (javy)",
			cookieName:     "name",
			cookieValue:    "javy",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"message": "Access granted"},
			shouldAbout:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()

			router.GET("/test", CookieTool(), successHandler)

			req, _ := http.NewRequest("GET", "/test", nil)

			if tt.cookieName != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookieName, Value: tt.cookieValue})
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "HTTP 状态码应匹配")

			var responseBody gin.H
			err := json.Unmarshal(w.Body.Bytes(), &responseBody)

			assert.NoError(t, err, "响应体应为有效的 JSON")

			assert.Equal(t, tt.expectedBody, responseBody, "响应体内容应匹配")
			// 检查请求是否被中止 (Gin 的 Abort() 方法设置了 c.IsAborted() 为 true)
			// 注意：我们无法直接访问 c.IsAborted()，但可以通过检查响应内容来推断是否中止。
			// 如果 body 是错误信息，则中止了；如果是成功信息，则没有中止。
			if tt.shouldAbout {
				assert.Contains(t, w.Body.String(), "Forbidden", "请求应被中止并返回错误信息")
			} else {
				assert.Contains(t, w.Body.String(), "Access granted", "请求应继续执行到 successHandler")
			}

		})
	}
}

func Test_HomeRouter(t *testing.T) {
	tests := []struct {
		name           string // description of this test case
		url            string
		cookieName     string
		cookieValue    string
		expectedStatus int
		expectedBody   gin.H
	}{
		{
			name:           "No Cookie Test",
			url:            "/home",
			cookieName:     "",
			cookieValue:    "",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"error": "Forbidden with no cookie"},
		},
		{
			name:           "Not javy Cookie Test",
			url:            "/home",
			cookieName:     "name",
			cookieValue:    "not_javy",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"error": "Forbidden with no cookie"},
		},
		{
			name:           "With javy Cookie Test",
			url:            "/home",
			cookieName:     "name",
			cookieValue:    "javy",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"error": "Your home page"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := setupRouter()

			req, _ := http.NewRequest("GET", tt.url, nil)
			if tt.cookieName != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookieName, Value: tt.cookieValue})
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "HTTP 状态码应匹配")
			var responseBody gin.H
			err := json.Unmarshal(w.Body.Bytes(), &responseBody)
			assert.NoError(t, err, "响应体应为有效的 JSON")
			assert.Equal(t, tt.expectedBody, responseBody, "响应体内容应匹配")

		})
	}
}
func Test_LoginRouter(t *testing.T) {
	tests := []struct {
		name           string // description of this test case
		url            string
		cookieName     string
		cookieValue    string
		expectedStatus int
		expectedBody   gin.H
	}{
		{
			name:           "No Cookie Test",
			url:            "/login",
			cookieName:     "",
			cookieValue:    "",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"data": "Login success"},
		},
		{
			name:           "Not javy Cookie Test",
			url:            "/login",
			cookieName:     "name",
			cookieValue:    "not_javy",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"data": "Login success"},
		},
		{
			name:           "With javy Cookie Test",
			url:            "/login",
			cookieName:     "name",
			cookieValue:    "javy",
			expectedStatus: http.StatusOK,
			expectedBody:   gin.H{"data": "Login success"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := setupRouter()

			req, _ := http.NewRequest("GET", tt.url, nil)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			cookies := w.Result().Cookies()
			assert.Len(t, cookies, 1, "只有一个cookie")
			assert.Equal(t, "name", cookies[0].Name, "cookie 名应匹配")
			assert.Equal(t, "javy", cookies[0].Value, "cookie 值应匹配")

			assert.Equal(t, tt.expectedStatus, w.Code, "HTTP 状态码应匹配")
			var responseBody gin.H
			err := json.Unmarshal(w.Body.Bytes(), &responseBody)
			assert.NoError(t, err, "响应体应为有效的 JSON")
			assert.Equal(t, tt.expectedBody, responseBody, "响应体内容应匹配")
		})
	}
}
