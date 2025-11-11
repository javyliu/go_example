package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestFormatAsDate(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	formatted := formatAsDate(date)
	assert.Equal(t, "2024/06/01", formatted)
}

func TestRawTemplateRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/raw", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	// You may want to check for a substring if the template output is dynamic
	// assert.Contains(t, w.Body.String(), "2024/06/01")
	assert.NotEqual(t, len(w.Body.String()), 0)
	assert.Greater(t, len(w.Body.String()), 0)
}
