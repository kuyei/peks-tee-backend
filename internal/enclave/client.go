package enclave

import "context"

// EnclaveClient 定义了与 TEE enclave 交互的接口
// 未来会对接真实的 enclave 实现，当前使用 stub 实现
type EnclaveClient interface {
	// Ingest 将文档的关键字索引信息提交到 enclave
	// 未来会把 PEKS 密文丢给真实 enclave，这里先用原始 keyword 字符串占位
	// TODO: replace with real crypto / PEKS
	Ingest(ctx context.Context, docID string, keywords []string) error

	// SearchByKeyword 使用关键字查询匹配的 docID 列表
	// 未来会使用真实的 PEKS 搜索逻辑
	// TODO: replace with real crypto / PEKS
	SearchByKeyword(ctx context.Context, keyword string) ([]string, error)

	// SearchByTrapdoor 使用 trapdoor 查询匹配的 docID 列表
	// 这是预留的 trapdoor 查询接口，现在可以简单实现或直接调用 SearchByKeyword
	// TODO: replace with real crypto / PEKS
	SearchByTrapdoor(ctx context.Context, trapdoor string) ([]string, error)
}
