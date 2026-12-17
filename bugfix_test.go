package metrics

import (
	"errors"
	"sync"
	"testing"
)

func recovered(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

// upstream #276
func TestFixDebugGCStatsWithoutRegister(t *testing.T) {
	reset := func() {
		debugMetrics.GCStats.LastGC = nil
		registerDebugMetricsOnce = sync.Once{}
	}
	reset() // as at process start: nothing registered yet
	defer reset()
	r := NewRegistry()
	if p := recovered(func() { CaptureDebugGCStatsOnce(r) }); p != nil {
		t.Fatalf("panic: %v", p)
	}
	if r.Get("debug.GCStats.NumGC") == nil {
		t.Fatal("metrics not registered on the registry")
	}
}

func TestFixPrefixedCustomRegistry(t *testing.T) {
	p := NewPrefixedChildRegistry(&customRegistry{Registry: NewRegistry()}, "x.")
	if v := recovered(func() { p.Each(func(string, any) {}) }); v != nil {
		t.Fatalf("panic: %v", v)
	}
}

type customRegistry struct{ Registry }

type flakyHealth struct{ calls int }

func (f *flakyHealth) Check() {}
func (f *flakyHealth) Error() error {
	f.calls++
	if f.calls == 1 {
		return errors.New("down")
	}
	return nil
}
func (f *flakyHealth) Healthy()        {}
func (f *flakyHealth) Unhealthy(error) {}

func TestFixHealthcheckErrorRead(t *testing.T) {
	r := NewRegistry()
	r.(*StandardRegistry).metrics["h"] = &flakyHealth{}
	if v := recovered(func() { r.GetAll() }); v != nil {
		t.Fatalf("panic: %v", v)
	}
}

func TestFixExpDecayZeroReservoir(t *testing.T) {
	s := NewExpDecaySample(0, 0.015)
	if v := recovered(func() { s.Update(1) }); v != nil {
		t.Fatalf("panic: %v", v)
	}
}

// upstream #298/#266/#241: the arbiter goroutine never stopped
func TestFixArbiterStops(t *testing.T) {
	ma := &meterArbiter{meters: make(map[*StandardMeter]struct{})}
	a, b := newStandardMeter(), newStandardMeter()
	ma.add(a)
	ma.add(b)
	ma.remove(a)
	if !ma.started {
		t.Fatal("arbiter stopped while a meter is still alive")
	}
	ma.remove(b)
	if ma.started || len(ma.meters) != 0 {
		t.Fatalf("arbiter still running: started=%v meters=%d", ma.started, len(ma.meters))
	}
	ma.add(a) // it starts again
	if !ma.started {
		t.Fatal("arbiter did not restart")
	}
	ma.remove(a)
}

// Meters created and stopped from many goroutines while the arbiter ticks.
func TestFixArbiterAddRemoveRace(t *testing.T) {
	ma := &meterArbiter{meters: make(map[*StandardMeter]struct{})}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				m := newStandardMeter()
				ma.add(m)
				ma.tickMeters()
				ma.remove(m)
			}
		}()
	}
	wg.Wait()
	if ma.started || len(ma.meters) != 0 {
		t.Fatalf("started=%v meters=%d", ma.started, len(ma.meters))
	}
}
