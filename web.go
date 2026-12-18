package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 17720

func mux() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("content-type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	m.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1772","porta":%d}`, porta)
	})
	m.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		json.NewEncoder(w).Encode(analyze(demoInput()))
	})
	m.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w, err.Error(), 400); return }
		w.Header().Set("content-type", "application/json")
		json.NewEncoder(w).Encode(analyze(in))
	})
	return m
}

func serve() error {
	fmt.Printf("ARA 1772 Billiards and Snooker Notebook at http://127.0.0.1:%d\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux())
}
