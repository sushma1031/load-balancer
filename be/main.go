package main

import (
	"flag"
	"fmt"
)

func main() {
	var port = flag.String("P", "80", "The port to run the server on")
	
	flag.Parse()

	be := NewBackend()
	fmt.Printf("Starting server to listen on port %s...\n", *port)
	be.Run(*port)
}