//go:build windows

package netcheck

import (
	"fmt"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type mibIfTable2 struct {
	NumEntries uint32
	Table      [1]windows.MibIfRow2
}

// TrafficSample holds real-time network throughput in Mbps.
type TrafficSample struct {
	UpMbps    float64 `json:"up_mbps"`
	DownMbps  float64 `json:"down_mbps"`
	Timestamp int64   `json:"timestamp"`
}

func readTotals() (inOctets, outOctets uint64, err error) {
	var table *mibIfTable2
	r1, _, callErr := procGetIfTable2.Call(uintptr(unsafe.Pointer(&table)))
	if r1 != 0 {
		return 0, 0, fmt.Errorf("GetIfTable2: %w (code %d)", callErr, r1)
	}
	if table == nil {
		return 0, 0, fmt.Errorf("GetIfTable2 returned nil table")
	}
	defer procFreeMibTable.Call(uintptr(unsafe.Pointer(table)))

	count := int(table.NumEntries)
	if count == 0 {
		return 0, 0, nil
	}

	rows := unsafe.Slice(&table.Table[0], count)

	for i := range rows {
		row := &rows[i]
		if row.OperStatus != windows.IfOperStatusUp {
			continue
		}
		if row.Type == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		// Bit 0: HardwareInterface, Bit 1: FilterInterface (skip NDIS/WinDivert filter layers).
		const (
			flagHardware = 0x01
			flagFilter   = 0x02
		)
		if row.InterfaceAndOperStatusFlags&flagHardware == 0 {
			continue
		}
		if row.InterfaceAndOperStatusFlags&flagFilter != 0 {
			continue
		}
		inOctets += row.InOctets
		outOctets += row.OutOctets
	}
	return inOctets, outOctets, nil
}

// TrafficMonitor polls Win32 GetIfTable2 once per second only while started (widget visible).
type TrafficMonitor struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}
}

// NewTrafficMonitor constructs an idle TrafficMonitor.
func NewTrafficMonitor() *TrafficMonitor {
	return &TrafficMonitor{}
}

// Running reports whether the monitor loop is currently active.
func (tm *TrafficMonitor) Running() bool {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.running
}

// Start begins 1-second traffic sampling and invokes onSample on each interval.
// Safe to call repeatedly or after Stop.
func (tm *TrafficMonitor) Start(onSample func(TrafficSample)) {
	tm.mu.Lock()
	if tm.running {
		tm.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	tm.stopCh = stopCh
	tm.doneCh = doneCh
	tm.running = true
	tm.mu.Unlock()

	go tm.loop(stopCh, doneCh, onSample)
}

// Stop halts background polling immediately and waits for the goroutine to exit.
func (tm *TrafficMonitor) Stop() {
	tm.mu.Lock()
	if !tm.running {
		tm.mu.Unlock()
		return
	}
	stopCh := tm.stopCh
	doneCh := tm.doneCh
	tm.running = false
	tm.mu.Unlock()

	close(stopCh)
	<-doneCh
}

func (tm *TrafficMonitor) loop(stopCh <-chan struct{}, doneCh chan<- struct{}, onSample func(TrafficSample)) {
	defer close(doneCh)

	prevIn, prevOut, err := readTotals()
	hasBaseline := err == nil
	prevTime := time.Now()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case now := <-ticker.C:
			curIn, curOut, readErr := readTotals()
			if readErr != nil {
				continue
			}
			if !hasBaseline {
				prevIn, prevOut = curIn, curOut
				prevTime = now
				hasBaseline = true
				continue
			}

			elapsed := now.Sub(prevTime).Seconds()
			if elapsed <= 0 {
				elapsed = 1.0
			}

			var deltaIn, deltaOut uint64
			if curIn >= prevIn {
				deltaIn = curIn - prevIn
			}
			if curOut >= prevOut {
				deltaOut = curOut - prevOut
			}

			prevIn, prevOut = curIn, curOut
			prevTime = now

			downMbps := round2(float64(deltaIn) * 8.0 / elapsed / 1_000_000.0)
			upMbps := round2(float64(deltaOut) * 8.0 / elapsed / 1_000_000.0)

			if onSample != nil {
				onSample(TrafficSample{
					UpMbps:    upMbps,
					DownMbps:  downMbps,
					Timestamp: now.Unix(),
				})
			}
		}
	}
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
