package scanner

import (
	"fmt"
	"net"
	"sort"
	"time"

	"github.com/prashantkoirala/recona/internal/model"
	"github.com/prashantkoirala/recona/internal/worker"
)

// ScanPort checks if a single port is open on the given IP.
func ScanPort(ip string, port int, timeoutMs int) bool {
	addr := fmt.Sprintf("%s:%d", ip, port)
	timeout := time.Duration(timeoutMs) * time.Millisecond

	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// ScanPorts scans all given ports on a single IP using a worker pool.
// Returns a sorted slice of open port numbers.
func ScanPorts(ip string, ports []int, timeoutMs int, numWorkers int) []int {
	jobs := make([]func() int, len(ports))
	for i, port := range ports {
		port := port
		jobs[i] = func() int {
			if ScanPort(ip, port, timeoutMs) {
				return port
			}
			return -1
		}
	}

	results := worker.RunWithResults(numWorkers, jobs)

	var openPorts []int
	for _, port := range results {
		if port != -1 {
			openPorts = append(openPorts, port)
		}
	}
	sort.Ints(openPorts)
	return openPorts
}

// ScanAliveHosts performs port scanning on all alive hosts.
// Non-alive hosts are returned unchanged.
func ScanAliveHosts(hosts []model.Host, ports []int, timeoutMs int, numWorkers int) []model.Host {
	results := make([]model.Host, len(hosts))

	jobs := make([]func(), 0)
	for i, host := range hosts {
		i, host := i, host
		results[i] = host
		if !host.Alive {
			continue
		}
		jobs = append(jobs, func() {
			openPorts := ScanPorts(host.IP, ports, timeoutMs, numWorkers)
			results[i].OpenPorts = openPorts
		})
	}

	worker.Run(numWorkers, jobs)
	return results
}
