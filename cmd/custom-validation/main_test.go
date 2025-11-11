package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func setupRouterForTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	route := setupRouter()
	return route
}

func TestBookable_ValidDates(t *testing.T) {
	route := setupRouterForTest()

	today := time.Now()
	checkIn := today.AddDate(0, 0, 1).Format("2006-01-02")
	checkOut := today.AddDate(0, 0, 2).Format("2006-01-02")

	u := "/bookable?check_in=" + url.QueryEscape(checkIn) + "&check_out=" + url.QueryEscape(checkOut)
	req := httptest.NewRequest(http.MethodGet, u, nil)
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if resp["message"] != "Booking dates are valid!" {
		t.Fatalf("unexpected response: %v", resp)
	}
}

func TestBookable_PastCheckIn(t *testing.T) {
	route := setupRouterForTest()

	today := time.Now()
	checkIn := today.AddDate(0, 0, -1).Format("2006-01-02") // yesterday => invalid
	checkOut := today.AddDate(0, 0, 1).Format("2006-01-02")

	u := "/bookable?check_in=" + url.QueryEscape(checkIn) + "&check_out=" + url.QueryEscape(checkOut)
	req := httptest.NewRequest(http.MethodGet, u, nil)
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	fmt.Println("=======", w.Code)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for past check_in, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBookable_CheckOutBeforeCheckIn(t *testing.T) {
	route := setupRouterForTest()

	today := time.Now()
	checkIn := today.AddDate(0, 0, 5).Format("2006-01-02")
	checkOut := today.AddDate(0, 0, 3).Format("2006-01-02") // before checkIn => invalid

	fmt.Println(checkIn, checkOut)

	u := "/bookable?check_in=" + url.QueryEscape(checkIn) + "&check_out=" + url.QueryEscape(checkOut)
	req := httptest.NewRequest(http.MethodGet, u, nil)
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	fmt.Println("=======", w.Code)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for checkout before checkin, got %d, body: %s", w.Code, w.Body.String())
	}
}
