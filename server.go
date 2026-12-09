package main

import (
	"fmt"
	"log"
	"net/http"

	"interface/web"
)

func main() {
	mux := http.NewServeMux()
	web.SetupRoutes(mux)

	port := ":8080"
	fmt.Printf("Starting server at http://localhost%s\n", port)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal(err)
	}
}
