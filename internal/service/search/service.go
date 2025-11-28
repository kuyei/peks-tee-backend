package search

import (
	"context"

	"peks-tee-backend/internal/enclave"
	"peks-tee-backend/internal/storage"
)

// Service 提供搜索和文档上传的业务逻辑
type Service struct {
	enclaveClient enclave.EnclaveClient
	docStore      storage.DocumentStore
}

// NewService 创建一个新的搜索服务
func NewService(enclaveClient enclave.EnclaveClient, docStore storage.DocumentStore) *Service {
	return &Service{
		enclaveClient: enclaveClient,
		docStore:      docStore,
	}
}

// UploadDocument 上传文档并更新索引
// TODO: replace with real crypto / PEKS
func (s *Service) UploadDocument(ctx context.Context, docID string, encryptedDocument string, keywords []string) error {
	// 保存加密文档
	if err := s.docStore.Save(ctx, docID, encryptedDocument); err != nil {
		return err
	}

	// 更新 enclave 索引
	// TODO: replace with real crypto / PEKS
	// 未来这里需要将 keywords 转换为 PEKS 密文后再传给 enclave
	if err := s.enclaveClient.Ingest(ctx, docID, keywords); err != nil {
		return err
	}

	return nil
}

// SearchByKeyword 根据关键字搜索文档
// TODO: replace with real crypto / PEKS
func (s *Service) SearchByKeyword(ctx context.Context, keyword string) ([]string, error) {
	// 直接使用关键字搜索，未来需要使用真实的 PEKS 搜索逻辑
	// TODO: replace with real crypto / PEKS
	return s.enclaveClient.SearchByKeyword(ctx, keyword)
}

// SearchByTrapdoor 根据 trapdoor 搜索文档
// TODO: replace with real crypto / PEKS
func (s *Service) SearchByTrapdoor(ctx context.Context, trapdoor string) ([]string, error) {
	// 使用 trapdoor 搜索，未来需要实现真实的 trapdoor 搜索逻辑
	// TODO: replace with real crypto / PEKS
	return s.enclaveClient.SearchByTrapdoor(ctx, trapdoor)
}
