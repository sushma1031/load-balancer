package main

import (
	"fmt"
	"log"
	"net/http"
)

type Backend struct {}

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Printf("\nReceived request from %s\n", req.RemoteAddr)
	fmt.Printf("%s %s %s\n", req.Method, req.URL.Path, req.Proto)
	fmt.Printf("Host: %s\n", req.Host)
	fmt.Printf("User-Agent: %s\n", req.Header.Get("User-Agent"))
	fmt.Printf("Accept: %s\n", req.Header.Get("Accept"))

	fmt.Println("\nReplied with a hello message")

	// Response
	fmt.Fprintln(w, "Hello from Backend Server")
}
func health (w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "Up")
}

func NewBackend () *Backend {
	return &Backend{}
}

func (b *Backend) Run(port string) {
	http.HandleFunc("/health", health)
	http.HandleFunc("/", hello)

	err := http.ListenAndServe(":" + port, nil)
	if err != nil {
		log.Fatal(err)
	}
}