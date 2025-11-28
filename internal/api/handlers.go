package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"peks-tee-backend/internal/service/search"
)

// Handler 负责处理 HTTP 请求，并通过 search.Service 执行业务逻辑
type Handler struct {
	SearchService search.Service
}

// Handlers 与 Handler 等价，保留旧类型以兼容已有调用方
type Handlers = Handler

// NewHandlers 创建 handler，并将 search.Service 存储在结构体中
func NewHandlers(searchService *search.Service) *Handlers {
	if searchService == nil {
		return nil
	}
	return &Handler{
		SearchService: *searchService,
	}
}

// HandleUpload 处理上传文档请求
func (h *Handler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req UploadDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	docID := strings.TrimSpace(req.DocID)
	encryptedDoc := strings.TrimSpace(req.EncryptedDocument)
	if docID == "" {
		writeError(w, http.StatusBadRequest, "doc_id is required")
		return
	}
	if encryptedDoc == "" {
		writeError(w, http.StatusBadRequest, "encrypted_document is required")
		return
	}

	if err := h.SearchService.UploadDocument(r.Context(), docID, encryptedDoc, req.Keywords); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upload document")
		return
	}

	writeJSON(w, http.StatusOK, UploadDocumentResponse{Status: "ok"})
}

// HandleSearchByKeyword 处理按关键字搜索请求
func (h *Handler) HandleSearchByKeyword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SearchByKeywordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	keyword := strings.TrimSpace(req.Keyword)
	if keyword == "" {
		writeError(w, http.StatusBadRequest, "keyword is required")
		return
	}

	docIDs, err := h.SearchService.SearchByKeyword(r.Context(), keyword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}

	writeJSON(w, http.StatusOK, SearchResponse{DocIDs: docIDs})
}

// UploadDocument 兼容旧命名，内部调用 HandleUpload
func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	h.HandleUpload(w, r)
}

// SearchByKeyword 兼容旧命名，内部调用 HandleSearchByKeyword
func (h *Handler) SearchByKeyword(w http.ResponseWriter, r *http.Request) {
	h.HandleSearchByKeyword(w, r)
}

// SearchByTrapdoor 处理 POST /search/by-trapdoor 请求
func (h *Handler) SearchByTrapdoor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SearchByTrapdoorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	docIDs, err := h.SearchService.SearchByTrapdoor(r.Context(), strings.TrimSpace(req.Trapdoor))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}

	writeJSON(w, http.StatusOK, SearchResponse{DocIDs: docIDs})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
