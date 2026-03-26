package scanner

import (
	"fmt"
	"net"
	"time"

	"github.com/prashantkoirala/recona/internal/model"
	"github.com/prashantkoirala/recona/internal/worker"
)

// ProbeHost checks if a host is alive by attempting TCP connections
// to the given ports. Returns true if any port responds.
func ProbeHost(ip string, ports []int, timeoutMs int) bool {
	timeout := time.Duration(timeoutMs) * time.Millisecond

	for _, port := range ports {
		addr := fmt.Sprintf("%s:%d", ip, port)
		conn, err := net.DialTimeout("tcp", addr, timeout)
		if err == nil {
			conn.Close()
			return true
		}
	}
	return false
}

// DiscoverHosts probes all given IPs and returns a slice of Host structs.
// Each host has its Alive field set based on TCP probe results.
func DiscoverHosts(ips []string, discoveryPorts []int, timeoutMs int, numWorkers int) []model.Host {
	if len(ips) == 0 {
		return nil
	}

	type hostResult struct {
		ip    string
		alive bool
	}

	jobs := make([]func() hostResult, len(ips))
	for i, ip := range ips {
		ip := ip // capture loop variable
		jobs[i] = func() hostResult {
			alive := ProbeHost(ip, discoveryPorts, timeoutMs)
			return hostResult{ip: ip, alive: alive}
		}
	}

	results := worker.RunWithResults(numWorkers, jobs)

	hosts := make([]model.Host, 0, len(results))
	for _, r := range results {
		hosts = append(hosts, model.Host{
			IP:    r.ip,
			Alive: r.alive,
		})
	}
	return hosts
}
