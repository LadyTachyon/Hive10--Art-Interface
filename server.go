// Package main runs the HTTP server for the art-decoder interface.
package main

import (
	"fmt"
	"log"
	"net/http"

	"interface/web"
)

// serverPort is the TCP address on which the HTTP server listens for requests.
const serverPort = ":8080"

// main sets up the web routes and starts the HTTP server on serverPort.
// It logs a startup message and exits with a fatal error if ListenAndServe fails.
func main() {
	mux := http.NewServeMux()
	web.SetupRoutes(mux)

	fmt.Printf("Starting server at http://localhost%s\n", serverPort)

	if err := http.ListenAndServe(serverPort, mux); err != nil {
		log.Fatal(err)
	}
}
