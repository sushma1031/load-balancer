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

### Backend Servers
```
cd be
go build -o bin/be
bin/be -P <port>
```
The same binary can be used to set up on different ports.

---
### Load Balancer

**Build:**
```
cd lb
go build -o bin/lb
```

**Run:**
```
bin/lb [OPTIONS] BACKEND_IP [BACKEND_IP...]
```

Options:
* `-P <port>`: Specifies the port on which the load balancer will listen.
Default: 80

* `-H <seconds>`: Sets the interval for performing periodic health checks on the backend servers.
Default: 120 (in seconds)

Positional Arguments:

* `BACKEND_IP`: One or more backend server addresses (e.g., localhost:8081). These must be provided after any flags.

**Example:**
```
bin/lb -P 8080 -H 10 127.1.1.0:8001 127.1.1.0:8002
```