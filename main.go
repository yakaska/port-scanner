package main

import (
	"flag"
	"fmt"
	"os"
	"port-scanner/scanner"
	"time"
)

const (
	workers   = 1024
	timeout   = 500 * time.Millisecond
	startPort = 1
	endPort   = 4096
)

func main() {
	targetPtr := flag.String("target", "", "target host to scan")
	workersPtr := flag.Int("workers", workers, "number of workers")
	timeoutPtr := flag.Duration("timeout", timeout, "timeout")
	startPortPtr := flag.Int("start", startPort, "start port")
	endPortPtr := flag.Int("end", endPort, "end port")
	flag.Parse()

	if *targetPtr == "" {
		if flag.NArg() < 1 {
			fmt.Fprintf(os.Stderr, "usage: %s [-target] <host>\n", os.Args[0])
			os.Exit(1)
		}
		*targetPtr = flag.Arg(0)
	}

	portScanner := scanner.NewPortScanner(
		*targetPtr,
		*workersPtr,
		*timeoutPtr,
		*startPortPtr,
		*endPortPtr,
	)

	openPorts := Map(portScanner.Scan(), func(item scanner.PortResult) int {
		return item.Port
	})

	fmt.Println(openPorts)
}

func Map[T, V any](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}
