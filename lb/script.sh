#!/bin/bash

build() {
    rm -f bin/lb
    go build -o bin/lb
}

run() {
    bin/lb -P 8000 "$@"
}

if [ "$1" == "-r" ]; then
    shift
    run "$@"
elif [ "$1" == "-h" ]; then
    echo "Usage: $0 [-r] [-h]"
    echo "  -r   Run only (skip build)"
    echo "  -h   Help"
else
    build
    run "$@"
fi