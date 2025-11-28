package main

import (
	"fmt"
	"log"
	"net/http"

	"peks-tee-backend/internal/api"
	"peks-tee-backend/internal/enclave"
	"peks-tee-backend/internal/service/search"
	"peks-tee-backend/internal/storage"
)

func main() {
	// 初始化依赖
	enclaveClient := enclave.NewInMemoryEnclaveClient()
	docStore := storage.NewInMemoryDocumentStore()
	searchService := search.NewService(enclaveClient, docStore)
	handlers := api.NewHandlers(searchService)

	// 设置路由
	mux := http.NewServeMux()
	mux.HandleFunc("/documents", handlers.UploadDocument)
	mux.HandleFunc("/search/by-keyword", handlers.SearchByKeyword)
	mux.HandleFunc("/search/by-trapdoor", handlers.SearchByTrapdoor)

	// 启动服务器
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /documents")
	fmt.Println("  POST /search/by-keyword")
	fmt.Println("  POST /search/by-trapdoor")

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
