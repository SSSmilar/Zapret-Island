package netcheck

import (
	"context"
	"fmt"
	"math"
	"net"
	"sync"
	"time"

	"zapret-island/internal/config"
)

const (
	defaultPingCount   = 10
	perPacketTimeout   = 1000 * time.Millisecond
	interPacketSpacing = 100 * time.Millisecond
)

// PingSeries runs a series of ICMP echo probes (default 10) via native Win32 IcmpSendEcho,
// falling back to TCP port connect when ICMP is blocked or yields 0 replies.
func PingSeries(ctx context.Context, host string, count int, tcpPort int) PingStats {
	if count <= 0 {
		count = defaultPingCount
	}
	stats := PingStats{
		Host:   host,
		Method: "none",
		Sent:   count,
	}

	ip, err := resolveIPv4(ctx, host)
	if err != nil {
		stats.LossPct = 100
		stats.Error = err.Error()
		return stats
	}
	stats.IP = ip.String()

	rtts, icmpErr := runICMPSeries(ctx, ip, count)
	if len(rtts) > 0 {
		stats.Method = "icmp"
		stats.Received = len(rtts)
		stats.LossPct, stats.AvgMs, stats.MinMs, stats.MaxMs, stats.JitterMs = computeStats(rtts, count)
		return stats
	}

	// Fallback to TCP connect if ICMP is blocked or unavailable and a TCP port is provided.
	if tcpPort > 0 && ctx.Err() == nil {
		tcpRTTs, tcpErr := runTCPSeries(ctx, ip.String(), tcpPort, count)
		if len(tcpRTTs) > 0 {
			stats.Method = "tcp"
			stats.Received = len(tcpRTTs)
			stats.LossPct, stats.AvgMs, stats.MinMs, stats.MaxMs, stats.JitterMs = computeStats(tcpRTTs, count)
			return stats
		}
		if tcpErr != nil && icmpErr == nil {
			icmpErr = tcpErr
		}
	}

	stats.LossPct = 100
	if icmpErr != nil {
		stats.Error = icmpErr.Error()
	} else {
		stats.Error = "100% packet loss"
	}
	return stats
}

func resolveIPv4(ctx context.Context, host string) (net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			return ip4, nil
		}
		return nil, fmt.Errorf("non-IPv4 literal: %s", host)
	}
	resolveCtx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(resolveCtx, "ip4", host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if ip4 := ip.To4(); ip4 != nil {
			return ip4, nil
		}
	}
	return nil, fmt.Errorf("no IPv4 address for %s", host)
}

func runICMPSeries(ctx context.Context, ip net.IP, count int) ([]float64, error) {
	handle, err := icmpOpen()
	if err != nil {
		return nil, err
	}
	defer icmpClose(handle)

	rtts := make([]float64, 0, count)
	var lastErr error
	for i := 0; i < count; i++ {
		if ctx.Err() != nil {
			return rtts, ctx.Err()
		}
		rtt, ok, echoErr := icmpEcho(handle, ip, perPacketTimeout)
		if ok {
			rtts = append(rtts, float64(rtt.Microseconds())/1000.0)
		} else if echoErr != nil {
			lastErr = echoErr
		}
		if i+1 < count && !sleepWithContext(ctx, interPacketSpacing) {
			return rtts, ctx.Err()
		}
	}
	return rtts, lastErr
}

func runTCPSeries(ctx context.Context, ipStr string, port int, count int) ([]float64, error) {
	addr := net.JoinHostPort(ipStr, fmt.Sprintf("%d", port))
	dialer := net.Dialer{Timeout: perPacketTimeout}

	rtts := make([]float64, 0, count)
	var lastErr error
	for i := 0; i < count; i++ {
		if ctx.Err() != nil {
			return rtts, ctx.Err()
		}
		dialCtx, cancel := context.WithTimeout(ctx, perPacketTimeout)
		start := time.Now()
		conn, err := dialer.DialContext(dialCtx, "tcp4", addr)
		elapsed := time.Since(start)
		cancel()

		if err == nil {
			_ = conn.Close()
			rtts = append(rtts, float64(elapsed.Microseconds())/1000.0)
		} else {
			lastErr = err
		}
		if i+1 < count && !sleepWithContext(ctx, interPacketSpacing) {
			return rtts, ctx.Err()
		}
	}
	return rtts, lastErr
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func computeStats(rtts []float64, sent int) (loss, avg, minVal, maxVal, jitter float64) {
	if sent <= 0 {
		return 0, 0, 0, 0, 0
	}
	received := len(rtts)
	loss = round1(float64(sent-received) / float64(sent) * 100.0)
	if received == 0 {
		return loss, 0, 0, 0, 0
	}

	minVal = rtts[0]
	maxVal = rtts[0]
	var sum float64
	var jitterSum float64
	for i, v := range rtts {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		if i > 0 {
			jitterSum += math.Abs(v - rtts[i-1])
		}
	}

	avg = round1(sum / float64(received))
	minVal = round1(minVal)
	maxVal = round1(maxVal)
	if received >= 2 {
		jitter = round1(jitterSum / float64(received-1))
	}
	return loss, avg, minVal, maxVal, jitter
}

// MeasureValorant probes all configured Valorant servers and the general ping host (e.g. 1.1.1.1) in parallel.
func MeasureValorant(ctx context.Context, servers []config.ValorantServer, generalHost string) ([]ValorantResult, PingStats) {
	results := make([]ValorantResult, len(servers))
	var general PingStats

	var wg sync.WaitGroup
	for i, srv := range servers {
		wg.Add(1)
		go func(idx int, s config.ValorantServer) {
			defer wg.Done()
			port := s.TCPPort
			if port <= 0 {
				port = 443
			}
			stats := PingSeries(ctx, s.Host, defaultPingCount, port)
			results[idx] = ValorantResult{
				ID:     s.ID,
				Name:   s.Name,
				Region: s.Region,
				Host:   s.Host,
				Stats:  stats,
			}
		}(i, srv)
	}

	if generalHost != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			general = PingSeries(ctx, generalHost, defaultPingCount, 443)
		}()
	}

	wg.Wait()
	return results, general
}
