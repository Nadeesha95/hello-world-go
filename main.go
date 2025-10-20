package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func main() {
	http.HandleFunc("/hello-world", helloHandler)
	http.ListenAndServe(":8080", nil)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))

	if name == "" {
		sendError(w)
		return
	}

	first := strings.ToLower(string(name[0]))

	if first >= "a" && first <= "m" {
		sendMessage(w, "Hello "+name)
	} else if first >= "n" && first <= "z" {
		sendError(w)
	} else {
		sendError(w)
	}
}

func sendMessage(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{"message": msg}
	json.NewEncoder(w).Encode(response)
}

func sendError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	response := map[string]string{"error": "Invalid Input"}
	json.NewEncoder(w).Encode(response)
}