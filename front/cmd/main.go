package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/", fs)

	port := os.Getenv("SERVER_PORT")

	fmt.Printf("starting on :%s", port)

	http.ListenAndServe(fmt.Sprintf(":%s", port), mux)
}
