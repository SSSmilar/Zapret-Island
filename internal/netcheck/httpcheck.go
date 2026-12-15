package netcheck

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// CheckTimeout is the hard per-probe timeout specified by the design.
const CheckTimeout = 2500 * time.Millisecond

func checkEndpoint(ctx context.Context, rawURL string, requireTLS13 bool) EndpointResult {
	return checkEndpointWithTLS(ctx, rawURL, requireTLS13, nil)
}

func checkEndpointWithTLS(ctx context.Context, rawURL string, requireTLS13 bool, tlsOverride *tls.Config) EndpointResult {
	res := EndpointResult{URL: rawURL}

	minTLS := uint16(tls.VersionTLS12)
	if requireTLS13 {
		minTLS = tls.VersionTLS13
	}

	var tlsCfg *tls.Config
	if tlsOverride != nil {
		tlsCfg = tlsOverride.Clone()
		if tlsCfg.MinVersion == 0 {
			tlsCfg.MinVersion = minTLS
		}
	} else {
		tlsCfg = &tls.Config{MinVersion: minTLS}
	}

	var rttMu sync.Mutex
	var tcpRTTMs float64
	dialer := &net.Dialer{Timeout: CheckTimeout}

	tr := &http.Transport{
		Proxy:               nil,
		DisableKeepAlives:   true,
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: CheckTimeout,
		DialContext: func(dCtx context.Context, network, addr string) (net.Conn, error) {
			host, port, splitErr := net.SplitHostPort(addr)
			if splitErr == nil {
				if ip, resolveErr := resolveIPv4(dCtx, host); resolveErr == nil {
					t0 := time.Now()
					conn, err := dialer.DialContext(dCtx, "tcp4", net.JoinHostPort(ip.String(), port))
					if err == nil {
						rttMu.Lock()
						tcpRTTMs = float64(time.Since(t0).Microseconds()) / 1000.0
						rttMu.Unlock()
					}
					return conn, err
				}
			}
			t0 := time.Now()
			conn, err := dialer.DialContext(dCtx, network, addr)
			if err == nil {
				rttMu.Lock()
				tcpRTTMs = float64(time.Since(t0).Microseconds()) / 1000.0
				rttMu.Unlock()
			}
			return conn, err
		},
		TLSClientConfig: tlsCfg,
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{
		Transport: tr,
		Timeout:   CheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	probeCtx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(probeCtx, http.MethodHead, rawURL, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "ZapretIsland/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		res.Error = err.Error()
		return res
	}
	_ = resp.Body.Close()

	rttMu.Lock()
	measuredRTT := tcpRTTMs
	rttMu.Unlock()

	res.OK = true
	res.Status = resp.StatusCode
	res.RTTMs = round1(measuredRTT)
	res.LatencyMs = round1(elapsed)
	if resp.TLS != nil {
		res.TLSVersion = tlsVersionName(resp.TLS.Version)
	}
	return res
}

func checkService(ctx context.Context, id, name string, urls []string, requireTLS13 bool) ServiceResult {
	res := ServiceResult{
		ID:        id,
		Name:      name,
		Endpoints: make([]EndpointResult, len(urls)),
	}
	if len(urls) == 0 {
		res.Error = "no endpoints configured"
		return res
	}

	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func(idx int, target string) {
			defer wg.Done()
			res.Endpoints[idx] = checkEndpoint(ctx, target, requireTLS13)
		}(i, u)
	}
	wg.Wait()

	allOK := true
	var sumRTT float64
	var sumMs float64
	var okCount int
	var firstErr string

	for _, ep := range res.Endpoints {
		if ep.OK {
			sumRTT += ep.RTTMs
			sumMs += ep.LatencyMs
			okCount++
		} else {
			allOK = false
			if firstErr == "" {
				firstErr = ep.Error
			}
		}
	}

	res.OK = allOK
	if okCount > 0 {
		res.RTTMs = round1(sumRTT / float64(okCount))
		res.LatencyMs = round1(sumMs / float64(okCount))
	}
	if !allOK {
		res.Error = firstErr
	}
	return res
}

func normalizeDomainURL(raw string) (fullURL string, label string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	parsed, err := url.Parse(s)
	if err != nil || parsed.Host == "" {
		return s, raw
	}
	return s, parsed.Host
}

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	default:
		return ""
	}
}
