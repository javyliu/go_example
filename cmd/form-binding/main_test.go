package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func setupRouterForTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/book", bookingHandler)
	return r
}

func TestBooking_Success_NoCheckout(t *testing.T) {
	route := setupRouterForTest()

	checkIn := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	form := url.Values{}
	form.Set("name", "alice")
	form.Set("check_in", checkIn)

	req := httptest.NewRequest(http.MethodPost, "/book", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any

	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v, body: %s", err, w.Body.String())
	}
	fmt.Println("--------", resp)

	if resp["name"] != "alice" {
		t.Fatalf("expected name alice, got %v", resp["name"])
	}
	if _, ok := resp["check_in"]; !ok {
		t.Fatalf("expected check_in in response, got %v", resp)
	}
	if _, ok := resp["check_out"]; ok {
		t.Fatalf("did not expect check_out in response, got %v", resp)
	}
}

func TestBooking_Success_WithCheckout(t *testing.T) {
	route := setupRouterForTest()

	checkIn := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	checkOut := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	form := url.Values{}
	form.Set("name", "bob")
	form.Set("check_in", checkIn)
	form.Set("check_out", checkOut)

	req := httptest.NewRequest(http.MethodPost, "/book", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v, body: %s", err, w.Body.String())
	}

	if resp["name"] != "bob" {
		t.Fatalf("expected name bob, got %v", resp["name"])
	}
	if _, ok := resp["check_in"]; !ok {
		t.Fatalf("expected check_in in response, got %v", resp)
	}
	if _, ok := resp["check_out"]; !ok {
		t.Fatalf("expected check_out in response, got %v", resp)
	}
}

func TestBooking_MissingName_ReturnsBadRequest(t *testing.T) {
	route := setupRouterForTest()

	checkIn := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	form := url.Values{}
	// name missing
	form.Set("check_in", checkIn)

	req := httptest.NewRequest(http.MethodPost, "/book", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	fmt.Println(w.Body.String())
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for missing required field, got %d, body: %s", w.Code, w.Body.String())
	}

	if !strings.Contains(w.Body.String(), "error") {
		t.Fatalf("expected response body to contain error message, got %s", w.Body.String())
	}
}
