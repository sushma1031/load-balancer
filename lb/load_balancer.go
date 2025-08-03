package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
)

type Backend struct {
	IP string
	Up bool
}

type LoadBalancer struct {
	backends    []*Backend
	currentIdx	int
	mu          sync.Mutex
}

func NewLoadBalancer(backendIPs []string) *LoadBalancer {
	backends := make([]*Backend, len(backendIPs))
	for i, ip := range backendIPs {
		backends[i] = &Backend{IP: ip, Up: true}
	}
	return &LoadBalancer{backends: backends, currentIdx: 0, mu: sync.Mutex{}}
}


// TODO: Handle race condition while updating server state
func (lb *LoadBalancer) CheckHealth() {
	fmt.Println("\nRunning health checks...")
	client := &http.Client{}

	for i, b := range lb.backends {
		url := fmt.Sprintf("http://%v/health", b.IP)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			fmt.Printf("error creating health check request for %s: %v\n", b.IP, err)
			continue
		}

		res, err := client.Do(req)
		if err != nil {
			fmt.Printf("Server down %s: %v\n", b.IP, err)
			lb.backends[i].Up = false
			continue
		}

		if res.StatusCode == 200 {
			if !b.Up {
				lb.backends[i].Up = true
			}
		} else {
			fmt.Printf("Server error: %s %d", b.IP, res.StatusCode)
			lb.backends[i].Up = false
		}

		res.Body.Close()
	} 
}

func (lb *LoadBalancer) Run(port string) {
	http.HandleFunc("/", lb.root)
	err := http.ListenAndServe(":" + port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

// TODO: try sync/atomic for fairer RR
func (lb *LoadBalancer) nextHealthyBackend() error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.currentIdx = (lb.currentIdx + 1) % len(lb.backends)

	start := lb.currentIdx
	
	for !lb.backends[lb.currentIdx].Up {
		lb.currentIdx = (lb.currentIdx + 1) % len(lb.backends)

		if lb.currentIdx == start {
			return fmt.Errorf("all servers down")
		}
	}
	return nil
}

func (lb *LoadBalancer) root(w http.ResponseWriter, req *http.Request) {
	fmt.Printf("\nReceived request from %s\n", req.RemoteAddr)
	fmt.Printf("%s %s %s\n", req.Method, req.URL.Path, req.Proto)
	fmt.Printf("Host: %s\n", req.Host)
	fmt.Printf("User-Agent: %s\n", req.Header.Get("User-Agent"))
	fmt.Printf("Accept: %s\n", req.Header.Get("Accept"))

	err := lb.nextHealthyBackend()
	if err != nil {
		fmt.Printf("\nError: %v\n", err)
		http.Error(w, "Service Temporarily Unavailable", http.StatusServiceUnavailable)
		return
	}

	forwardURL := fmt.Sprintf("http://%v/", lb.backends[lb.currentIdx].IP)
	forwardReq, err := http.NewRequest("GET", forwardURL, nil)
	if err != nil {
    	fmt.Printf("Error creating request: %v\n", err)
		return
	}
	forwardReq.Host = req.Host
	forwardReq.Header.Set("User-Agent", req.Header.Get("User-Agent"))
	forwardReq.Header.Set("Accept", req.Header.Get("Accept"))

	client := &http.Client{}
	res, err := client.Do(forwardReq)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer res.Body.Close()
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	fmt.Printf("\nResponse from server [%d]: %s %s\n", lb.currentIdx, res.Proto, res.Status)
	
	fmt.Fprintf(w, "%s\n", string(body))
}

