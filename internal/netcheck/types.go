package netcheck

// EndpointResult holds the outcome of probing a single HTTP/TLS or STUN endpoint.
type EndpointResult struct {
	URL        string  `json:"url"`
	OK         bool    `json:"ok"`
	RTTMs      float64 `json:"rtt_ms"`
	LatencyMs  float64 `json:"latency_ms"`
	Status     int     `json:"status,omitempty"`
	TLSVersion string  `json:"tls_version,omitempty"`
	Error      string  `json:"error,omitempty"`
}

// ServiceResult aggregates endpoint checks for a logical service (YouTube, Discord, Riot Auth, etc.).
type ServiceResult struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	OK        bool             `json:"ok"`
	RTTMs     float64          `json:"rtt_ms"`
	LatencyMs float64          `json:"latency_ms"`
	Endpoints []EndpointResult `json:"endpoints,omitempty"`
	Error     string           `json:"error,omitempty"`
}

// PingStats holds latency, jitter, and packet loss metrics from a probe series.
type PingStats struct {
	Host     string  `json:"host"`
	IP       string  `json:"ip,omitempty"`
	Method   string  `json:"method"` // "icmp" | "tcp" | "none"
	Sent     int     `json:"sent"`
	Received int     `json:"received"`
	LossPct  float64 `json:"loss_pct"`
	AvgMs    float64 `json:"avg_ms"`
	MinMs    float64 `json:"min_ms"`
	MaxMs    float64 `json:"max_ms"`
	JitterMs float64 `json:"jitter_ms"`
	Error    string  `json:"error,omitempty"`
}

// ValorantResult pairs a configured Valorant server with its measured PingStats.
type ValorantResult struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Region string    `json:"region"`
	Host   string    `json:"host"`
	Stats  PingStats `json:"stats"`
}

// Report contains the complete result of a network check pass.
type Report struct {
	Timestamp       int64            `json:"timestamp"`
	TimestampText   string           `json:"timestamp_text"`
	Strategy        string           `json:"strategy"`
	YouTube         ServiceResult    `json:"youtube"`
	DiscordWeb      ServiceResult    `json:"discord_web"`
	DiscordVoice    ServiceResult    `json:"discord_voice"`
	RiotAuth        ServiceResult    `json:"riot_auth"`
	Services        []ServiceResult  `json:"services,omitempty"`
	Valorant        []ValorantResult `json:"valorant"`
	General         PingStats        `json:"general"`
	Custom          []ServiceResult  `json:"custom,omitempty"`
	Score           int              `json:"score"`
	MaxScore        int              `json:"max_score"`
	AvgPingMs       float64          `json:"avg_ping_ms"`
	ValorantAvgLoss float64          `json:"valorant_avg_loss"`
	BestValorant    string           `json:"best_valorant,omitempty"`
}

// ComputeScore computes Score, MaxScore, AvgPingMs, ValorantAvgLoss, and BestValorant.
func (r *Report) ComputeScore() {
	if len(r.Services) > 0 {
		r.MaxScore = len(r.Services)
		score := 0
		var rttSum float64
		var rttCount int
		for _, s := range r.Services {
			if s.OK {
				score++
				rtt := s.RTTMs
				if rtt <= 0 {
					rtt = s.LatencyMs
				}
				if rtt > 0 {
					rttSum += rtt
					rttCount++
				}
			}
		}
		r.Score = score
		if rttCount > 0 {
			r.AvgPingMs = round1(rttSum / float64(rttCount))
		} else {
			r.AvgPingMs = 0
		}
	} else {
		r.MaxScore = 4
		score := 0
		if r.YouTube.OK {
			score++
		}
		if r.DiscordWeb.OK {
			score++
		}
		if r.DiscordVoice.OK {
			score++
		}
		if r.RiotAuth.OK {
			score++
		}
		r.Score = score

		var pingSum float64
		var pingCount int
		for _, v := range r.Valorant {
			if v.Stats.Received > 0 {
				pingSum += v.Stats.AvgMs
				pingCount++
			}
		}
		if pingCount > 0 {
			r.AvgPingMs = round1(pingSum / float64(pingCount))
		} else {
			r.AvgPingMs = 0
		}
	}

	var lossSum float64
	bestAvg := -1.0
	bestID := ""

	for _, v := range r.Valorant {
		lossSum += v.Stats.LossPct
		if v.Stats.Received > 0 {
			if bestAvg < 0 || v.Stats.AvgMs < bestAvg {
				bestAvg = v.Stats.AvgMs
				bestID = v.ID
			}
		}
	}

	if len(r.Valorant) > 0 {
		r.ValorantAvgLoss = round1(lossSum / float64(len(r.Valorant)))
	} else {
		r.ValorantAvgLoss = 0
	}
	r.BestValorant = bestID
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
