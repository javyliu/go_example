package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		time.Sleep(1 * time.Second) // Simulate a long-running process
		c.String(http.StatusOK, "Hello World")
	})
	return r
}

func TestGracefulShutdown(t *testing.T) {
	router := setupTestRouter()
	server := httptest.NewServer(router)
	defer server.Close()

	// Create a channel to simulate os.Signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	errCh := make(chan error, 1)
	// Start the server in a goroutine
	go func() {
		_, err := http.Get(server.URL)
		// if err != nil {
		// 	t.Fatalf("failed to make request: %v", err)
		// }
		fmt.Println("--------------", err)
		errCh <- err
	}()

	// Simulate sending an interrupt signal
	time.Sleep(100 * time.Millisecond) // Give the server time to start
	quit <- os.Interrupt

	// Allow some time for the server to handle the shutdown
	time.Sleep(500 * time.Millisecond)

	// Check if the goroutine returned an error and report it in the main test goroutine
	select {
	case reqErr := <-errCh:
		if reqErr != nil {
			t.Errorf("failed to make request: %v", reqErr) // Use t.Errorf instead of t.Fatalf
		}
	default:
		// request still in progress; do not call t.Fatalf from another goroutine
	}
	// Check if the server is still running
	resp, err := http.Get(server.URL)
	assert.Error(t, err, "expected error when server is shutting down")
	assert.Nil(t, resp, "expected response to be nil when server is shutting down")
}
