package main

import (
	"log"
	"net/http"

	"github.com/bukidai/omikuji-ai/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	// ハンドラーの登録
	// Go 1.22のルーティング機能(Method指定)を利用
	mux.HandleFunc("GET /omikuji", handler.HandleListOmikuji)
	mux.HandleFunc("GET /omikuji/random", handler.HandleRandomOmikuji)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
