package netcheck

import (
	"context"
	"sync"
	"time"

	"zapret-island/internal/config"
)

const maxParallelProbes = 24

// Checker coordinates parallel TLS/HTTP, UDP STUN, and ICMP/TCP probes.
type Checker struct {
	Cfg func() config.Config
}

// RunFull executes all configured service checks (15 targets), Valorant EU servers (10 packets),
// general ping host (1.1.1.1), and custom domains in parallel.
func (c *Checker) RunFull(ctx context.Context, strategy string) Report {
	return c.runChecks(ctx, strategy, defaultPingCount, true)
}

// RunBenchmarkCheck runs all 15 parallel service checks with a fast 3-second budget
// so benchmarking each .bat strategy completes in ~2.5-3 seconds.
func (c *Checker) RunBenchmarkCheck(ctx context.Context, strategy string) Report {
	benchCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.runChecks(benchCtx, strategy, 3, false)
}

func (c *Checker) runChecks(ctx context.Context, strategy string, pingCount int, includeValorant bool) Report {
	cfg := c.Cfg()
	servicesCfg := cfg.Services
	if len(servicesCfg) == 0 {
		servicesCfg = config.DefaultConfig("").Services
	}

	report := Report{
		Strategy: strategy,
		Custom:   make([]ServiceResult, len(cfg.CustomDomains)),
	}
	serviceResults := make([]ServiceResult, len(servicesCfg))

	sem := make(chan struct{}, maxParallelProbes)
	var wg sync.WaitGroup

	for i, svc := range servicesCfg {
		wg.Add(1)
		go func(idx int, probe config.ServiceProbe) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			serviceResults[idx] = checkService(ctx, probe.ID, probe.Name, probe.URLs, probe.RequireTLS13)
		}(i, svc)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		sem <- struct{}{}
		defer func() { <-sem }()
		report.DiscordVoice = CheckSTUN(ctx, cfg.StunServers)
	}()

	if includeValorant {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report.Valorant, report.General = MeasureValorant(ctx, cfg.ValorantServers, cfg.GeneralPingHost)
		}()
	} else {
		_ = pingCount
	}

	for i, domain := range cfg.CustomDomains {
		fullURL, label := normalizeDomainURL(domain)
		if fullURL == "" {
			continue
		}
		wg.Add(1)
		go func(idx int, target, hostLabel string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			report.Custom[idx] = checkService(ctx, hostLabel, hostLabel, []string{target}, false)
		}(i, fullURL, label)
	}

	wg.Wait()

	// Build ordered report.Services (inserting Discord Voice right after Discord Media / Discord Web)
	ordered := make([]ServiceResult, 0, len(serviceResults)+1)
	insertedVoice := false
	hasDiscordMedia := false
	for _, sr := range serviceResults {
		if sr.ID == "discord_media" {
			hasDiscordMedia = true
			break
		}
	}

	for _, sr := range serviceResults {
		ordered = append(ordered, sr)
		switch sr.ID {
		case "youtube":
			report.YouTube = sr
		case "discord_web":
			report.DiscordWeb = sr
			if !hasDiscordMedia {
				ordered = append(ordered, report.DiscordVoice)
				insertedVoice = true
			}
		case "discord_media":
			ordered = append(ordered, report.DiscordVoice)
			insertedVoice = true
		case "riot_auth":
			report.RiotAuth = sr
		}
	}
	if !insertedVoice {
		ordered = append(ordered, report.DiscordVoice)
	}
	report.Services = ordered

	compactCustom := report.Custom[:0]
	for _, item := range report.Custom {
		if item.ID != "" {
			compactCustom = append(compactCustom, item)
		}
	}
	report.Custom = compactCustom

	now := time.Now()
	report.Timestamp = now.Unix()
	report.TimestampText = now.Format("02.01.2006 15:04")
	report.ComputeScore()
	return report
}

// RunValorant runs all configured Valorant EU server series and the general ping host check.
func (c *Checker) RunValorant(ctx context.Context) ([]ValorantResult, PingStats) {
	cfg := c.Cfg()
	return MeasureValorant(ctx, cfg.ValorantServers, cfg.GeneralPingHost)
}
