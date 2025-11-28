package api

// UploadDocumentRequest 上传文档的请求结构
type UploadDocumentRequest struct {
	DocID             string   `json:"doc_id"`
	EncryptedDocument string   `json:"encrypted_document"`
	Keywords          []string `json:"keywords"`
}

// UploadDocumentResponse 上传文档的响应结构
type UploadDocumentResponse struct {
	Status string `json:"status"`
}

// SearchByKeywordRequest 按关键字搜索的请求结构
type SearchByKeywordRequest struct {
	Keyword string `json:"keyword"`
}

// SearchByTrapdoorRequest 按 trapdoor 搜索的请求结构
type SearchByTrapdoorRequest struct {
	Trapdoor string `json:"trapdoor"`
}

// SearchResponse 搜索响应结构
type SearchResponse struct {
	DocIDs []string `json:"doc_ids"`
}
