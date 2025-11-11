package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAceTemplate(t *testing.T) {
	r := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ace-example", nil)
	r.ServeHTTP(w, req)
	expected := `<!DOCTYPE html><html><head><title>Ace Example</title><meta charset="utf-8"></head><body><h1>Hello Ace & Ace Example-----------</h1></body></html>`

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, expected, w.Body.String())
}
