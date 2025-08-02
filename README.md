# Load Balancer

More details here: [Build your own load balancer](https://codingchallenges.fyi/challenges/challenge-load-balancer/)

This project implements a simple load balancer in Go using a round-robin scheduling mechanism. Users must provide a list of backend server IP addresses along with the corresponding ports on which the server is listening.

## Requirements

- Go (>= 1.20)

## Installation
1. Clone the repository
2. Navigate to `lb/` and run `go mod tidy`
3. Navigate to `be/` and run `go mod tidy`

## Usage

**Backend Servers**
```
cd be
go build -o bin/be
bin/be -P <port>
```
The same binary can be used to set up on different ports.

---
**Load Balancer**

Build:
```
cd lb
go build -o bin/lb
```

Run with a custom port and backend servers:
```
./lb -P <load_balancer_port> <IP1:PORT1> <IP2:PORT2> ...
```

Example:
```
./lb -P 8080 127.1.1.0:8001 127.1.1.0:8002
```