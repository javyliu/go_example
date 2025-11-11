package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Test ForwardMid: when "Forward: ok" header is present, middleware should use http.DefaultTransport.RoundTrip
type fakeRT struct {
	resp *http.Response
}

// implement RoundTrip
func (f *fakeRT) RoundTrip(req *http.Request) (*http.Response, error) {
	if f.resp != nil {
		return f.resp, nil
	}
	return &http.Response{
		StatusCode: 200,
		Header:     http.Header{"X-Fake": {"yes"}},
		Body:       http.NoBody,
	}, nil
}
func Test_ForwardMid_UsesTransportWhenHeaderSet(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// fake RoundTripper to avoid real network calls

	original := http.DefaultTransport

	defer func() {
		http.DefaultTransport = original
	}()

	http.DefaultTransport = &fakeRT{
		resp: &http.Response{
			StatusCode: 201,
			Header:     http.Header{"X-Proxy": {"ok"}},
			Body:       http.NoBody,
		},
	}

	router := gin.New()
	// downstream handler should not be reached when middleware handles the request
	router.GET("/test", ForwardMid, func(c *gin.Context) {
		c.String(http.StatusOK, "downstream")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Forward", "ok")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code, "expected status from fake transport")
	assert.Equal(t, "ok", w.Header().Get("X-Proxy"), "expected header copied from fake transport")
	// ensure downstream handler was not invoked
	return_body := w.Body.String()
	fmt.Println("----------", return_body)
	if strings.Contains(return_body, "downstream") {
		t.Fatalf("downstream handler should not have been called")
	}
}

// Test ForwardMid: when header absent, middleware should call next handler
func Test_ForwardMid_CallsNextWhenNoHeader(t *testing.T) {
	// gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", ForwardMid, func(c *gin.Context) {
		c.String(http.StatusOK, "downstream")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "downstream")
}

// Test Reverse: proxies request to backend server and returns backend response

type notifyingRecorder struct {
	*httptest.ResponseRecorder
	ch chan bool
}

func (r *notifyingRecorder) CloseNotify() <-chan bool {
	return r.ch
}

func NewNotifyingRecorder() *notifyingRecorder {
	return &notifyingRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		ch:               make(chan bool, 1),
	}
}
func Test_Reverse_ProxiesToBackend(t *testing.T) {
	gin.SetMode(gin.TestMode)

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "yes")
		w.WriteHeader(202)
		w.Write([]byte("backend body"))
	}))

	defer backend.Close()

	//  http.CloseNotifier
	router := gin.New()
	fmt.Println("====background.URL:", backend.URL)
	router.Any("/*proxyPath", Reverse(backend.URL))

	req := httptest.NewRequest("GET", "/foo", nil)
	// w := httptest.NewRecorder()
	w := NewNotifyingRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, 202, w.Code)
	assert.Equal(t, "yes", w.Header().Get("X-Backend"))
	assert.Contains(t, w.Body.String(), "backend body")
}
