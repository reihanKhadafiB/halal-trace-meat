package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const maxDocumentBytes = 10 << 20

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type documentResponse struct {
	CID         string `json:"cid"`
	Name        string `json:"name"`
	Size        string `json:"size"`
	ContentType string `json:"contentType"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	addr := envOr("HTTP_ADDR", ":8080")
	ipfsAPI := envOr("IPFS_API_URL", "http://127.0.0.1:5001")
	fabric := newFabricRegistry(logger)
	defer fabric.close()
	queryGateway := fabric.queryGateway()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(healthResponse{Status: "ok", Service: "halal-trace-api"})
	})
	mux.HandleFunc("GET /api/v1/batches", getBatches(queryGateway, logger))
	mux.HandleFunc("GET /api/v1/batches/{batchID}", getBatch(queryGateway, logger))
	mux.HandleFunc("GET /api/v1/batches/{batchID}/history", getBatchHistory(queryGateway, logger))
	mux.Handle("POST /api/v1/documents", fabric.requireRole([]string{"rph", "auditor", "distributor", "retail"}, func(w http.ResponseWriter, r *http.Request, _ string, _ *fabricGateway) {
		uploadDocument(logger, ipfsAPI).ServeHTTP(w, r)
	}))
	mux.Handle("POST /api/v1/batches", fabric.requireRole([]string{"rph"}, createBatch(logger)))
	mux.Handle("POST /api/v1/batches/{batchID}/approve", fabric.requireRole([]string{"auditor"}, approveBatch(logger)))
	mux.Handle("POST /api/v1/batches/{batchID}/transfer", fabric.requireRole([]string{"rph", "distributor"}, initiateTransfer(logger)))
	mux.Handle("POST /api/v1/batches/{batchID}/accept", fabric.requireRole([]string{"distributor", "retail"}, acceptTransfer(logger)))

	server := &http.Server{
		Addr:              addr,
		Handler:           requestLog(logger, corsMiddleware(envOr("API_CORS_ORIGIN", "http://localhost:3000"), mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       35 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	logger.Info("API listening", "addr", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("API stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}

func uploadDocument(logger *slog.Logger, ipfsAPI string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxDocumentBytes+(1<<20))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				writeError(w, http.StatusRequestEntityTooLarge, "request exceeds the upload limit")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid multipart request or request too large")
			return
		}
		defer r.MultipartForm.RemoveAll()

		file, header, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "multipart field 'file' is required")
			return
		}
		defer file.Close()
		if header.Size <= 0 || header.Size > maxDocumentBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "document must be between 1 byte and 10 MiB")
			return
		}
		data, err := io.ReadAll(io.LimitReader(file, maxDocumentBytes+1))
		if err != nil {
			writeError(w, http.StatusBadRequest, "could not read uploaded document")
			return
		}
		if len(data) == 0 || len(data) > maxDocumentBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "document must be between 1 byte and 10 MiB")
			return
		}
		contentType := http.DetectContentType(data[:min(len(data), 512)])
		if contentType != "application/pdf" && contentType != "image/jpeg" && contentType != "image/png" {
			writeError(w, http.StatusUnsupportedMediaType, "only PDF, JPEG, and PNG documents are accepted")
			return
		}
		name := filepath.Base(header.Filename)
		if name == "." || name == string(filepath.Separator) || strings.TrimSpace(name) == "" {
			writeError(w, http.StatusBadRequest, "document filename is invalid")
			return
		}

		cid, size, err := addToIPFS(r.Context(), ipfsAPI, name, contentType, data)
		if err != nil {
			logger.Error("IPFS document upload failed", "error", err)
			writeError(w, http.StatusBadGateway, "document storage is unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(documentResponse{CID: cid, Name: name, Size: size, ContentType: contentType})
	}
}

func addToIPFS(ctx context.Context, endpoint, name, contentType string, data []byte) (string, string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, name))
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return "", "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", "", err
	}
	if err := writer.Close(); err != nil {
		return "", "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/api/v0/add?pin=true&cid-version=1&wrap-with-directory=false", &body)
	if err != nil {
		return "", "", err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", "", err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", "", fmt.Errorf("IPFS returned status %s", response.Status)
	}
	var result struct {
		Hash string `json:"Hash"`
		Size string `json:"Size"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return "", "", err
	}
	if result.Hash == "" {
		return "", "", fmt.Errorf("IPFS returned an empty CID")
	}
	return result.Hash, result.Size, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func requestLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
	})
}

func corsMiddleware(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions && origin == allowedOrigin {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
