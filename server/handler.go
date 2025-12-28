package main

import (
	"fmt"
	"net/http"
)

func run_server() error {
	http.HandleFunc("/", index)
	http.HandleFunc("/index", index)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return err
	}
	return nil
}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Header: %s\n", r.Header)
	fmt.Printf("Body: %s\n", r.Body)
	w.Write([]byte("Hello world"))
}

func get_state(w http.ResponseWriter, r *http.Request) {

}
