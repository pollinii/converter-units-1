package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"converter-units-1/backend"
)

type request struct {
	Category string  `json:"category"`
	Value    float64 `json:"value"`
	From     string  `json:"from"`
	To       string  `json:"to"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/convert", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "Method not allowed", 405); return }
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "Некорректный запрос", 400); return }
		result, err := backend.Convert(req.Category, req.Value, req.From, req.To)
		if err != nil { http.Error(w, err.Error(), 400); return }
		writeJSON(w, map[string]any{"result": result})
	})
	mux.HandleFunc("/api/math", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "Method not allowed", 405); return }
		var req struct { Type string `json:"type"`; A float64 `json:"a"`; B float64 `json:"b"`; C float64 `json:"c"`; Expression string `json:"expression"` }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "Некорректный запрос", 400); return }
		result, err := backend.Math(req.Type, req.A, req.B, req.C, req.Expression)
		if err != nil { http.Error(w, err.Error(), 400); return }
		writeJSON(w, result)
	})
	mux.HandleFunc("/api/physics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "Method not allowed", 405); return }
		var req struct { Formula string `json:"formula"`; A float64 `json:"a"`; B float64 `json:"b"`; C float64 `json:"c"` }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "Некорректный запрос", 400); return }
		result, err := backend.Physics(req.Formula, req.A, req.B, req.C)
		if err != nil { http.Error(w, err.Error(), 400); return }
		writeJSON(w, result)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join("frontend", filepath.Clean("/"+r.URL.Path))
		if r.URL.Path == "/" { path = "frontend/index.html" }
		if _, err := os.Stat(path); err != nil { http.NotFound(w, r); return }
		http.ServeFile(w, r, path)
	})
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	log.Printf("Конвертер запущен: http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

var _ = strings.TrimSpace
var _ = strconv.Itoa
