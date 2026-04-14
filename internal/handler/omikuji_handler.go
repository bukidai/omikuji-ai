package handler

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/bukidai/omikuji-ai/internal/model"
)

func init() {
	// Goの古いバージョン用にシードを初期化しておきます
	// （Go 1.20以降ではグローバルなシードの初期化は自動で行われます）
	rand.Seed(time.Now().UnixNano())
}

// HandleListOmikuji はおみくじの全リストを返すハンドラーです
func HandleListOmikuji(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	list := model.GetAll()
	if err := json.NewEncoder(w).Encode(list); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleRandomOmikuji はランダムに1つのおみくじ結果を返すハンドラーです
func HandleRandomOmikuji(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	list := model.GetAll()
	index := rand.Intn(len(list))
	result := list[index]

	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
