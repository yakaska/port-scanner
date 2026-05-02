package scanner

import (
	"fmt"
	"net"
	"port-scanner/utils"
	"sync"
	"sync/atomic"
	"time"
)

type PortResult struct {
	Port int
	Open bool
	Err  error
}

type PortScanner struct {
	Target    string
	Workers   int
	Timeout   time.Duration
	StartPort int
	EndPort   int
}

func NewPortScanner(
	target string,
	workers int,
	timeout time.Duration,
	startPort int,
	endPort int,
) *PortScanner {
	return &PortScanner{
		Target:    target,
		Workers:   workers,
		Timeout:   timeout,
		StartPort: startPort,
		EndPort:   endPort,
	}
}

func (p *PortScanner) Scan() []PortResult {
	ports := p.generatePorts()
	results := make(chan PortResult)

	var wg sync.WaitGroup
	for range p.Workers {
		wg.Add(1)
		go p.worker(ports, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return p.collect(results)
}

func (p *PortScanner) collect(results <-chan PortResult) []PortResult {
	total := int64(p.EndPort - p.StartPort + 1)
	var processed atomic.Int64
	var openPorts []PortResult

	done := make(chan struct{})
	go utils.ProgressBar(&processed, total, done)

	for r := range results {
		processed.Add(1)
		if r.Open {
			openPorts = append(openPorts, r)
		}
	}
	close(done)

	return openPorts
}

func (p *PortScanner) worker(ports chan int, results chan PortResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for port := range ports {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", p.Target, port), p.Timeout)
		if err != nil {
			results <- PortResult{port, false, err}
			continue
		}
		conn.Close()
		results <- PortResult{port, true, nil}
	}
}

func (p *PortScanner) generatePorts() chan int {
	ports := make(chan int)
	go func() {
		for i := p.StartPort; i <= p.EndPort; i++ {
			ports <- i
		}
		close(ports)
	}()
	return ports
}
