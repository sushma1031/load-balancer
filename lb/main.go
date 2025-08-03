package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	var port = flag.String("P", "80", "The port to run the load balancer on")
	var healthCheckInterval = flag.Int("H", 120, "The health check interval (seconds)")

	flag.Parse()

	ips := flag.Args()
	if len(ips) == 0 {
		fmt.Println("Error: No backend IP addresses provided.")
		return
	}

	lb := NewLoadBalancer(ips)
	go scheduleHealthCheck(lb, *healthCheckInterval)
	
	fmt.Printf("Starting load balancer (%s)...\n", *port)
	lb.Run(*port)
}

func scheduleHealthCheck(lb *LoadBalancer, interval int) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)

	for range ticker.C{
		lb.CheckHealth()
	}
}
