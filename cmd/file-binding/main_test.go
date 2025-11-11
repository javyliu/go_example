package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupRouterForTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return setupRouter()
}

func createMultipartBody(t *testing.T, fieldName, filename, content string, extraFields map[string]string) (contentType string, body *bytes.Buffer) {
	t.Helper()
	body = &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// add extra form fields
	for k, v := range extraFields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("write field %s error: %v", k, err)
		}
	}

	part, err := writer.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("create form file error: %v", err)
	}
	if _, err := io.Copy(part, bytes.NewBufferString(content)); err != nil {
		t.Fatalf("copy file content error: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer error: %v", err)
	}
	return writer.FormDataContentType(), body
}

func TestUpload_Success(t *testing.T) {
	route := setupRouterForTest()

	// create temp dir and switch into it so uploaded file is written to an isolated location
	tmpDir, err := os.MkdirTemp("", "upload-test-*")
	if err != nil {
		t.Fatalf("mkdir temp dir error: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	origWd, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir temp dir error: %v", err)
	}
	defer os.Chdir(origWd)

	filename := "testfile.txt"
	fileContent := "hello upload"
	ct, body := createMultipartBody(t, "file", filename, fileContent, map[string]string{
		"name":  "alice",
		"email": "alice@example.com",
	})

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	// verify saved file exists with expected content
	savedPath := filepath.Join(tmpDir, filepath.Base(filename))
	b, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("expected saved file %s, read error: %v", savedPath, err)
	}
	if string(b) != fileContent {
		t.Fatalf("saved file content mismatch: want %q got %q", fileContent, string(b))
	}
}

func TestUpload_MissingFile(t *testing.T) {
	route := setupRouterForTest()

	// build multipart body without "file" part
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("name", "bob")
	_ = writer.WriteField("email", "bob@example.com")
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	route.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 when file missing, got %d, body: %s", w.Code, w.Body.String())
	}
}
