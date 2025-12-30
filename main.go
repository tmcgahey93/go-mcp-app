package main

import (
	"encoding/json"
	"log"
	"net/http"
)

//-----Request/Response Types-----

type SumRequest struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
}

type SumResponse struct {
	Result float64 `json:"message"`
}

type EchoRequest struct {
	Message string `json:"message"`
}

type EchoResponse struct {
	Echoed    string `json:"echoed"`
	Length    int    `json:"length"`
	Uppercase string `json:"uppercase"`
}

//Handlers

func sumHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	resp := SumResponse{
		Result: req.A + req.B,
	}

	writeJSON(w, http.StatusOK, resp)
}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	var req EchoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	msg := req.Message

	resp := EchoResponse{
		Echoed:    msg,
		Length:    len(msg),
		Uppercase: toUpper(msg),
	}

	writeJSON(w, http.StatusOK, resp)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

//--------------------Helpers-------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "applicatio/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("error writing JSON response: %v", err)
	}
}

func toUpper(s string) string {
	//Local helper instead of strings.ToUpper just show "business logic" spot.
	//In real code, you'd obviously use strings.ToUpper(s).

	b := []rune(s)
	for i, r := range b {
		//crude uppercasing for ASCII letters; fine for a demo
		if r >= 'a' && r <= 'z' {
			b[i] = r - ('a' - 'A')
		}
	}

	return string(b)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/sum", sumHandler)
	mux.HandleFunc("/echo", echoHandler)

	addr := ":8080"
	log.Printf("Go MCP demo service listening %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal("server error: % v", err)
	}
}
