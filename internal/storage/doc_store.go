package storage

import (
	"context"
	"sync"
)

// DocumentStore 定义了文档存储接口
type DocumentStore interface {
	// Save 保存加密文档
	Save(ctx context.Context, docID string, encryptedDocument string) error

	// Get 根据 docID 获取加密文档
	Get(ctx context.Context, docID string) (string, error)

	// Delete 删除文档
	Delete(ctx context.Context, docID string) error
}

// InMemoryDocumentStore 是 DocumentStore 的内存实现
// 用于开发和测试，未来可以替换为持久化存储
type InMemoryDocumentStore struct {
	mu        sync.RWMutex
	documents map[string]string // docID -> encryptedDocument
}

// NewInMemoryDocumentStore 创建一个新的内存文档存储
func NewInMemoryDocumentStore() *InMemoryDocumentStore {
	return &InMemoryDocumentStore{
		documents: make(map[string]string),
	}
}

// Save 保存加密文档到内存
func (s *InMemoryDocumentStore) Save(ctx context.Context, docID string, encryptedDocument string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.documents[docID] = encryptedDocument
	return nil
}

// Get 从内存获取加密文档
func (s *InMemoryDocumentStore) Get(ctx context.Context, docID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	doc, exists := s.documents[docID]
	if !exists {
		return "", ErrDocumentNotFound
	}

	return doc, nil
}

// Delete 从内存删除文档
func (s *InMemoryDocumentStore) Delete(ctx context.Context, docID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.documents, docID)
	return nil
}

// ErrDocumentNotFound 表示文档未找到的错误
var ErrDocumentNotFound = &DocumentNotFoundError{}

// DocumentNotFoundError 文档未找到错误类型
type DocumentNotFoundError struct{}

func (e *DocumentNotFoundError) Error() string {
	return "document not found"
}
