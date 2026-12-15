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
	stressHistoryLimit       = 60
	defaultStressProbeEvery  = 250 * time.Millisecond
	defaultStressEmitEvery   = 500 * time.Millisecond
	defaultStressPacketTout  = 1000 * time.Millisecond
	defaultStressHandleCount = 6
)

// StressServerMetrics holds live streaming telemetry for a single Valorant server.
type StressServerMetrics struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Region      string    `json:"region"`
	Host        string    `json:"host"`
	Sent        int       `json:"sent"`
	Lost        int       `json:"lost"`
	LossPct     float64   `json:"lossPct"`
	CurrentMs   float64   `json:"currentMs"`
	MinMs       float64   `json:"minMs"`
	AvgMs       float64   `json:"avgMs"`
	MaxMs       float64   `json:"maxMs"`
	JitterMs    float64   `json:"jitterMs"`
	Spikes      int       `json:"spikes"`
	History     []float64 `json:"history"`
	Verdict     string    `json:"verdict"`
	VerdictCode string    `json:"verdictCode"` // "" | "clean" | "spikes" | "loss"
}

// StressSnapshot represents a full multi-server snapshot emitted to the frontend.
type StressSnapshot struct {
	Running       bool                  `json:"running"`
	ElapsedSec    int                   `json:"elapsedSec"`
	TotalSec      int                   `json:"totalSec"`
	StrategyLabel string                `json:"strategyLabel"`
	ZapretActive  bool                  `json:"zapretActive"`
	Servers       []StressServerMetrics `json:"servers"`
}

// ComputeStressVerdict classifies a finished stress test server summary into
// Чисто ("clean"), Спайки ("spikes"), or Потери ("loss").
func ComputeStressVerdict(sent, lost, spikes int, lossPct, jitterMs float64) (code, label string) {
	if sent <= 0 {
		return "", ""
	}
	if lossPct >= 1.0 {
		return "loss", "Потери"
	}
	if lost == 0 && lossPct == 0 && spikes <= 2 && jitterMs <= 15.0 {
		return "clean", "Чисто"
	}
	return "spikes", "Спайки"
}

type probeSlot struct {
	done bool
	ok   bool
	ms   float64
}

type stressServerState struct {
	mu      sync.Mutex
	srv     config.ValorantServer
	slots   []probeSlot
	nextSeq int
	history []float64
	rtts    []float64
	sent    int
	lost    int
	lastMs  float64
}

func newStressServerState(srv config.ValorantServer, totalPackets int) *stressServerState {
	if totalPackets < 1 {
		totalPackets = 1
	}
	return &stressServerState{
		srv:     srv,
		slots:   make([]probeSlot, totalPackets),
		history: make([]float64, 0, stressHistoryLimit),
		rtts:    make([]float64, 0, totalPackets),
	}
}

func (s *stressServerState) record(seq int, ok bool, ms float64) {
	if seq < 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if seq >= len(s.slots) {
		extra := make([]probeSlot, seq-len(s.slots)+1)
		s.slots = append(s.slots, extra...)
	}
	if ok {
		ms = round1(ms)
	} else {
		ms = -1
	}
	s.slots[seq] = probeSlot{
		done: true,
		ok:   ok,
		ms:   ms,
	}

	for s.nextSeq < len(s.slots) && s.slots[s.nextSeq].done {
		slot := s.slots[s.nextSeq]
		s.sent++
		if slot.ok {
			s.lastMs = slot.ms
			s.rtts = append(s.rtts, slot.ms)
			s.appendHistoryLocked(slot.ms)
		} else {
			s.lost++
			s.lastMs = -1
			s.appendHistoryLocked(-1)
		}
		s.nextSeq++
	}
}

func (s *stressServerState) appendHistoryLocked(val float64) {
	if len(s.history) >= stressHistoryLimit {
		copy(s.history, s.history[1:])
		s.history[len(s.history)-1] = val
		return
	}
	s.history = append(s.history, val)
}

func (s *stressServerState) snapshot(running bool) StressServerMetrics {
	s.mu.Lock()
	defer s.mu.Unlock()

	hist := make([]float64, len(s.history))
	copy(hist, s.history)

	m := StressServerMetrics{
		ID:        s.srv.ID,
		Name:      s.srv.Name,
		Region:    s.srv.Region,
		Host:      s.srv.Host,
		Sent:      s.sent,
		Lost:      s.lost,
		CurrentMs: s.lastMs,
		History:   hist,
	}

	if s.sent > 0 {
		lossPct := round1(float64(s.lost) / float64(s.sent) * 100.0)
		if s.lost > 0 && lossPct == 0 {
			lossPct = 0.1
		}
		m.LossPct = lossPct
	}

	if len(s.rtts) > 0 {
		minVal := s.rtts[0]
		maxVal := s.rtts[0]
		var sum float64
		var jitterSum float64
		for i, v := range s.rtts {
			sum += v
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
			if i > 0 {
				jitterSum += math.Abs(v - s.rtts[i-1])
			}
		}
		avgVal := round1(sum / float64(len(s.rtts)))
		m.MinMs = round1(minVal)
		m.AvgMs = avgVal
		m.MaxMs = round1(maxVal)
		if len(s.rtts) >= 2 {
			m.JitterMs = round1(jitterSum / float64(len(s.rtts)-1))
		}
		for _, v := range s.rtts {
			if v > avgVal+20.0 || v > 120.0 {
				m.Spikes++
			}
		}
	}

	if !running {
		m.VerdictCode, m.Verdict = ComputeStressVerdict(m.Sent, m.Lost, m.Spikes, m.LossPct, m.JitterMs)
	}
	return m
}

// StressTester runs a concurrent streaming ICMP stress test across the configured Valorant servers.
type StressTester struct {
	Cfg           func() config.Config
	StrategyInfo  func() (label string, active bool)
	OnTick        func(StressSnapshot)
	ProbeInterval time.Duration
	EmitInterval  time.Duration
	PacketTimeout time.Duration

	mu       sync.Mutex
	running  bool
	cancel   context.CancelFunc
	lastSnap StressSnapshot
}

// IsRunning reports whether a Valorant stress test is currently active.
func (st *StressTester) IsRunning() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.running
}

// Status returns a copy of the latest stress test snapshot.
func (st *StressTester) Status() StressSnapshot {
	st.mu.Lock()
	defer st.mu.Unlock()
	return cloneStressSnapshot(st.lastSnap)
}

// Stop cancels any active stress test run.
func (st *StressTester) Stop() {
	st.mu.Lock()
	cancel := st.cancel
	st.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Start launches a streaming ICMP stress test for durationSec seconds (60 or 90).
func (st *StressTester) Start(parentCtx context.Context, durationSec int) error {
	if durationSec <= 0 {
		durationSec = 60
	}
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	probeEvery := st.ProbeInterval
	if probeEvery <= 0 {
		probeEvery = defaultStressProbeEvery
	}
	emitEvery := st.EmitInterval
	if emitEvery <= 0 {
		emitEvery = defaultStressEmitEvery
	}
	packetTout := st.PacketTimeout
	if packetTout <= 0 {
		packetTout = defaultStressPacketTout
	}

	var servers []config.ValorantServer
	if st.Cfg != nil {
		servers = st.Cfg().ValorantServers
	}
	if len(servers) == 0 {
		servers = config.DefaultValorantServers()
	}

	stratLabel := "Zapret ВЫКЛ"
	stratActive := false
	if st.StrategyInfo != nil {
		if l, active := st.StrategyInfo(); l != "" || active {
			stratLabel = l
			stratActive = active
		}
	}

	totalDuration := time.Duration(durationSec) * time.Second
	totalPackets := int(totalDuration / probeEvery)
	if totalPackets < 1 {
		totalPackets = 1
	}

	st.mu.Lock()
	if st.running {
		st.mu.Unlock()
		return fmt.Errorf("stress test already running")
	}

	ctx, cancel := context.WithCancel(parentCtx)
	states := make([]*stressServerState, len(servers))
	for i, srv := range servers {
		states[i] = newStressServerState(srv, totalPackets)
	}

	initSnap := buildStressSnapshot(states, true, 0, durationSec, stratLabel, stratActive)
	st.running = true
	st.cancel = cancel
	st.lastSnap = cloneStressSnapshot(initSnap)
	st.mu.Unlock()

	if st.OnTick != nil {
		st.OnTick(cloneStressSnapshot(initSnap))
	}

	go st.run(ctx, cancel, states, durationSec, totalPackets, probeEvery, emitEvery, packetTout, stratLabel, stratActive)
	return nil
}

func (st *StressTester) run(
	ctx context.Context,
	cancel context.CancelFunc,
	states []*stressServerState,
	totalSec int,
	totalPackets int,
	probeEvery time.Duration,
	emitEvery time.Duration,
	packetTout time.Duration,
	stratLabel string,
	stratActive bool,
) {
	defer cancel()

	startTime := time.Now()
	ips := make([]net.IP, len(states))
	pools := make([]chan uintptr, len(states))
	var closeOnce sync.Once
	var inflightWG sync.WaitGroup

	closePools := func() {
		closeOnce.Do(func() {
			for _, pool := range pools {
				if pool == nil {
					continue
				}
				close(pool)
				for h := range pool {
					icmpClose(h)
				}
			}
		})
	}

	for i, state := range states {
		ip, err := resolveIPv4(ctx, state.srv.Host)
		if err != nil {
			continue
		}
		ips[i] = ip
		pool := make(chan uintptr, defaultStressHandleCount)
		for k := 0; k < defaultStressHandleCount; k++ {
			h, openErr := icmpOpen()
			if openErr == nil {
				pool <- h
			}
		}
		pools[i] = pool
	}

	launchProbe := func(seq int) {
		for idx, state := range states {
			ip := ips[idx]
			pool := pools[idx]
			if ip == nil || pool == nil {
				state.record(seq, false, -1)
				continue
			}

			inflightWG.Add(1)
			go func(s *stressServerState, dest net.IP, hp chan uintptr, pktSeq int) {
				defer inflightWG.Done()

				var h uintptr
				select {
				case h = <-hp:
				case <-ctx.Done():
					return
				}

				rtt, ok, _ := icmpEcho(h, dest, packetTout)
				hp <- h

				if ctx.Err() != nil {
					return
				}
				if ok {
					s.record(pktSeq, true, float64(rtt.Microseconds())/1000.0)
				} else {
					s.record(pktSeq, false, -1)
				}
			}(state, ip, pool, seq)
		}
	}

	probeTicker := time.NewTicker(probeEvery)
	emitTicker := time.NewTicker(emitEvery)
	defer probeTicker.Stop()
	defer emitTicker.Stop()

	seq := 0
	launchProbe(seq)
	seq++

	cancelled := false
	for seq < totalPackets {
		select {
		case <-ctx.Done():
			cancelled = true
		case <-probeTicker.C:
			launchProbe(seq)
			seq++
		case <-emitTicker.C:
			elapsed := int(time.Since(startTime).Seconds())
			if elapsed > totalSec {
				elapsed = totalSec
			}
			snap := buildStressSnapshot(states, true, elapsed, totalSec, stratLabel, stratActive)
			st.setLastSnapshot(snap, true)
			if st.OnTick != nil {
				st.OnTick(cloneStressSnapshot(snap))
			}
		}
		if cancelled {
			break
		}
	}

	if cancelled {
		elapsed := int(time.Since(startTime).Seconds())
		if elapsed > totalSec {
			elapsed = totalSec
		}
		finalSnap := buildStressSnapshot(states, false, elapsed, totalSec, stratLabel, stratActive)
		st.finish(finalSnap)
		if st.OnTick != nil {
			st.OnTick(cloneStressSnapshot(finalSnap))
		}
		// Wait for any in-flight Win32 IcmpSendEcho calls before closing handles.
		go func() {
			inflightWG.Wait()
			closePools()
		}()
		return
	}

	// Natural completion: wait for the last wave of probes while still emitting ticks.
	doneCh := make(chan struct{})
	go func() {
		inflightWG.Wait()
		close(doneCh)
	}()

	waiting := true
	for waiting {
		select {
		case <-doneCh:
			waiting = false
		case <-ctx.Done():
			cancelled = true
			waiting = false
		case <-emitTicker.C:
			elapsed := int(time.Since(startTime).Seconds())
			if elapsed > totalSec {
				elapsed = totalSec
			}
			snap := buildStressSnapshot(states, true, elapsed, totalSec, stratLabel, stratActive)
			st.setLastSnapshot(snap, true)
			if st.OnTick != nil {
				st.OnTick(cloneStressSnapshot(snap))
			}
		}
	}

	if cancelled {
		elapsed := int(time.Since(startTime).Seconds())
		if elapsed > totalSec {
			elapsed = totalSec
		}
		finalSnap := buildStressSnapshot(states, false, elapsed, totalSec, stratLabel, stratActive)
		st.finish(finalSnap)
		if st.OnTick != nil {
			st.OnTick(cloneStressSnapshot(finalSnap))
		}
		go func() {
			inflightWG.Wait()
			closePools()
		}()
		return
	}

	closePools()
	finalSnap := buildStressSnapshot(states, false, totalSec, totalSec, stratLabel, stratActive)
	st.finish(finalSnap)
	if st.OnTick != nil {
		st.OnTick(cloneStressSnapshot(finalSnap))
	}
}

func (st *StressTester) setLastSnapshot(snap StressSnapshot, running bool) {
	st.mu.Lock()
	st.running = running
	st.lastSnap = cloneStressSnapshot(snap)
	st.mu.Unlock()
}

func (st *StressTester) finish(snap StressSnapshot) {
	st.mu.Lock()
	st.running = false
	st.cancel = nil
	st.lastSnap = cloneStressSnapshot(snap)
	st.mu.Unlock()
}

func buildStressSnapshot(
	states []*stressServerState,
	running bool,
	elapsedSec int,
	totalSec int,
	strategyLabel string,
	zapretActive bool,
) StressSnapshot {
	servers := make([]StressServerMetrics, len(states))
	for i, s := range states {
		servers[i] = s.snapshot(running)
	}
	return StressSnapshot{
		Running:       running,
		ElapsedSec:    elapsedSec,
		TotalSec:      totalSec,
		StrategyLabel: strategyLabel,
		ZapretActive:  zapretActive,
		Servers:       servers,
	}
}

func cloneStressSnapshot(in StressSnapshot) StressSnapshot {
	out := in
	if in.Servers != nil {
		out.Servers = make([]StressServerMetrics, len(in.Servers))
		for i, srv := range in.Servers {
			cp := srv
			if srv.History != nil {
				cp.History = append([]float64(nil), srv.History...)
			} else {
				cp.History = []float64{}
			}
			out.Servers[i] = cp
		}
	} else {
		out.Servers = []StressServerMetrics{}
	}
	return out
}
