//go:build windows

package netcheck

import "testing"

func TestReadTotals_GetIfTable2(t *testing.T) {
	inOct, outOct, err := readTotals()
	if err != nil {
		t.Fatalf("readTotals failed: %v", err)
	}
	_ = inOct
	_ = outOct
}
