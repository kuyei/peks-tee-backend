package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"peks-tee-backend/internal/service/search"
)

// Handlers 包含所有 HTTP handler
type Handlers struct {
	searchService *search.Service
}

// NewHandlers 创建新的 handlers
func NewHandlers(searchService *search.Service) *Handlers {
	return &Handlers{
		searchService: searchService,
	}
}

// UploadDocument 处理 POST /documents 请求
func (h *Handlers) UploadDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UploadDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := h.searchService.UploadDocument(ctx, req.DocID, req.EncryptedDocument, req.Keywords); err != nil {
		http.Error(w, fmt.Sprintf("Failed to upload document: %v", err), http.StatusInternalServerError)
		return
	}

	resp := UploadDocumentResponse{
		Status: "ok",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// SearchByKeyword 处理 POST /search/by-keyword 请求
func (h *Handlers) SearchByKeyword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SearchByKeywordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	docIDs, err := h.searchService.SearchByKeyword(ctx, req.Keyword)
	if err != nil {
		http.Error(w, fmt.Sprintf("Search failed: %v", err), http.StatusInternalServerError)
		return
	}

	resp := SearchResponse{
		DocIDs: docIDs,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// SearchByTrapdoor 处理 POST /search/by-trapdoor 请求
func (h *Handlers) SearchByTrapdoor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SearchByTrapdoorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	// TODO: replace with real crypto / PEKS
	// 暂时可以简单调用同一个 SearchByKeyword 或返回空
	docIDs, err := h.searchService.SearchByTrapdoor(ctx, req.Trapdoor)
	if err != nil {
		http.Error(w, fmt.Sprintf("Search failed: %v", err), http.StatusInternalServerError)
		return
	}

	resp := SearchResponse{
		DocIDs: docIDs,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
