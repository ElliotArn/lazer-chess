package main

import (
	"fmt"
	"net/http"
)


func run_server() error {
	http.HandleFunc("/", index)
	http.HandleFunc("/state", state)
	http.HandleFunc("/start", start)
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

func state(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		w.Write(serialize_board(board))
	}
}

func start(w http.ResponseWriter, r *http.Request) {
	board, err := initilize_board(8, 8)
	if err != nil{
		fmt.Println(err)
	}

	fmt.Printf("Header: %s\n", r.Header)
	fmt.Printf("Body: %s\n", r.Body)
	w.Write([]byte("Hello world"))
}
