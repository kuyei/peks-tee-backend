package enclave

import (
	"context"
	"sync"
)

// InMemoryEnclaveClient 是 EnclaveClient 的内存 stub 实现
// 用于开发和测试，未来用真实的 enclave 实现替换
type InMemoryEnclaveClient struct {
	mu    sync.RWMutex
	index map[string]map[string]struct{} // keyword -> docID set
}

// NewInMemoryEnclaveClient 创建一个新的内存 stub enclave 客户端
func NewInMemoryEnclaveClient() *InMemoryEnclaveClient {
	return &InMemoryEnclaveClient{
		index: make(map[string]map[string]struct{}),
	}
}

// Ingest 将文档的关键字索引信息添加到内存索引中
// TODO: replace with real crypto / PEKS
func (c *InMemoryEnclaveClient) Ingest(ctx context.Context, docID string, keywords []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, keyword := range keywords {
		if c.index[keyword] == nil {
			c.index[keyword] = make(map[string]struct{})
		}
		c.index[keyword][docID] = struct{}{}
	}

	return nil
}

// SearchByKeyword 在内存索引中搜索匹配的 docID 列表
// TODO: replace with real crypto / PEKS
func (c *InMemoryEnclaveClient) SearchByKeyword(ctx context.Context, keyword string) ([]string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	docIDSet, exists := c.index[keyword]
	if !exists {
		return []string{}, nil
	}

	docIDs := make([]string, 0, len(docIDSet))
	for docID := range docIDSet {
		docIDs = append(docIDs, docID)
	}

	return docIDs, nil
}

// SearchByTrapdoor 使用 trapdoor 搜索匹配的 docID 列表
func (c *InMemoryEnclaveClient) SearchByTrapdoor(ctx context.Context, trapdoor string) ([]string, error) {
	// TODO: 后续用真正 trapdoor 查询替换
	return c.SearchByKeyword(ctx, trapdoor)
}
