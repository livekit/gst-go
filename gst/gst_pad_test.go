package gst

import (
	"sync"
	"testing"
)

// Removing probes in batches overflows malloc's per-thread cache, so freed addresses reach other threads.
func TestPadProbeConcurrentAddRemove(t *testing.T) {
	Init(nil)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pad := NewPad("", PadDirectionSource)
			ids := make([]uint64, 32)
			for range 200 {
				for i := range ids {
					ids[i] = pad.AddProbe(PadProbeTypeBuffer, func(*Pad, *PadProbeInfo) PadProbeReturn { return PadProbeOK })
				}
				for _, id := range ids {
					pad.RemoveProbe(id)
				}
			}
		}()
	}
	wg.Wait()
}
