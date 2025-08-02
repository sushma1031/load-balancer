package main

import (
	"flag"
	"fmt"
)

func main() {
	var port = flag.String("P", "80", "The port to run the load balancer on")
	
	flag.Parse()

	ips := flag.Args()
	if len(ips) == 0 {
		fmt.Println("Error: No backend IP addresses provided.")
		return
	}

	lb := NewLoadBalancer(ips)
	fmt.Printf("Starting load balancer (%s)...\n", *port)
	lb.Run(*port)
}