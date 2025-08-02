package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

type LoadBalancer struct {
	backendIPs  []string
	currentIdx	int
}

func NewLoadBalancer(backendIPs []string) *LoadBalancer {
	return &LoadBalancer{backendIPs: backendIPs, currentIdx: 0}
}

func (lb *LoadBalancer) Run(port string) {
	http.HandleFunc("/", lb.root)
	err := http.ListenAndServe(":" + port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func (lb *LoadBalancer) root(w http.ResponseWriter, req *http.Request) {
	fmt.Printf("\nReceived request from %s\n", req.RemoteAddr)
	fmt.Printf("%s %s %s\n", req.Method, req.URL.Path, req.Proto)
	fmt.Printf("Host: %s\n", req.Host)
	fmt.Printf("User-Agent: %s\n", req.Header.Get("User-Agent"))
	fmt.Printf("Accept: %s\n", req.Header.Get("Accept"))

	lb.currentIdx = lb.currentIdx + 1
	if lb.currentIdx == len(lb.backendIPs){
		lb.currentIdx = 0
	}

	forwardURL := fmt.Sprintf("http://%v/", lb.backendIPs[lb.currentIdx])
	forwardReq, err := http.NewRequest("GET", forwardURL, nil)
	if err != nil {
    	fmt.Printf("error creating request: %v\n", err)
		return
	}
	forwardReq.Host = req.Host
	forwardReq.Header.Set("User-Agent", req.Header.Get("User-Agent"))
	forwardReq.Header.Set("Accept", req.Header.Get("Accept"))

	client := &http.Client{}
	res, err := client.Do(forwardReq)
	if err != nil {
		fmt.Printf("error making request: %v\n", err)
		return
	}
	defer res.Body.Close()
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("error reading response: %v\n", err)
		return
	}

	fmt.Printf("\nResponse from server [%d]: %s %s\n", lb.currentIdx, res.Proto, res.Status)
	
	fmt.Fprintf(w, "%s\n", string(body))
}

