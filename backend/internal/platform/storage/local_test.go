package storage_test

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/apex-gym-erp/backend/internal/platform/storage"
)

func TestLocalStorage_SaveImage_SecurityAndMagicBytes(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "uploads_test")
	if err != nil {
		t.Fatalf("error creando temp dir: %v", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	st, err := storage.NewLocalStorage(tmpDir)
	if err != nil {
		t.Fatalf("error creando LocalStorage: %v", err)
	}

	t.Run("Rejects disguised PHP script named .jpg", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "malicious.jpg")
		_, _ = part.Write([]byte("<?php system($_GET['cmd']); ?>"))
		_ = writer.Close()

		req := httptest.NewRequest("POST", "/", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		_ = req.ParseMultipartForm(2 << 20)

		file, header, err := req.FormFile("file")
		if err != nil {
			t.Fatalf("error obteniendo form file: %v", err)
		}
		defer func() {
			_ = file.Close()
		}()

		_, err = st.SaveImage(file, header)
		if err == nil {
			t.Errorf("esperaba error al rechazar script PHP camuflado como imagen, pero se guardó exitosamente")
		}
	})

	t.Run("Accepts valid PNG magic bytes", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "valid.png")
		_, _ = part.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82})
		_ = writer.Close()

		req := httptest.NewRequest("POST", "/", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		_ = req.ParseMultipartForm(2 << 20)

		file, header, err := req.FormFile("file")
		if err != nil {
			t.Fatalf("error obteniendo form file: %v", err)
		}
		defer func() {
			_ = file.Close()
		}()

		urlPath, err := st.SaveImage(file, header)
		if err != nil {
			t.Errorf("no esperaba error para PNG válido: %v", err)
		}
		if urlPath == "" {
			t.Errorf("esperaba ruta de archivo guardado")
		}
	})
}
