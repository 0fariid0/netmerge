package engine

import (
	"net"
	"time"

	"net-merge/internal/nics"
)

// Internet reachability probes: a TCP connect to a well-known anycast IP, bound to the NIC.
var probeTargets = [2][]string{
	Fam4: {"1.1.1.1:443", "8.8.8.8:443"},
	Fam6: {"[2606:4700:4700::1111]:443", "[2001:4860:4860::8888]:443"},
}

const (
	probeTimeout   = 2 * time.Second
	probeEveryUp   = 3 * time.Second
	probeEveryDown = 2 * time.Second
)

func probe(sl *Slot, f Family) bool {
	_, _, ok := measureProbe(sl, f, sl.ip(f))
	return ok
}

func measureProbe(sl *Slot, f Family, ip net.IP) (time.Duration, int, bool) {
	if ip == nil {
		return 0, -1, false
	}
	network := "tcp4"
	if f == Fam6 {
		network = "tcp6"
	}
	for i, t := range probeTargets[f] {
		d := net.Dialer{LocalAddr: &net.TCPAddr{IP: ip}, Control: nics.ForceEgress(sl.Index, f == Fam6), Timeout: probeTimeout}
		start := time.Now()
		if c, err := d.Dial(network, t); err == nil {
			c.Close()
			return max(time.Since(start), time.Microsecond), i, true
		}
	}
	return 0, -1, false
}

type probeJob struct {
	sl *Slot
	f  Family
	ip net.IP
}

// RunProbes checks every adapter's internet access per address family: new ones immediately,
// healthy ones occasionally, dead ones more often so they rejoin quickly. A tether with no data
// or a captive-portal Wi-Fi therefore never receives flows, and a recovered link is used again
// within seconds. Runs until stop is closed (nil = forever).
func (s *Scheduler) RunProbes(stop <-chan struct{}) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		for _, j := range s.probeDue() {
			go func() {
				defer j.sl.probing[j.f].Store(false)
				received := j.sl.bytesIn[j.f].Load()
				rtt, target, ok := measureProbe(j.sl, j.f, j.ip)
				s.mu.Lock()
				defer s.mu.Unlock()
				if !j.ip.Equal(j.sl.ip(j.f)) {
					return
				}
				quality := &j.sl.quality[j.f]
				if ok && quality.sampled && quality.target != target {
					*quality = linkQuality{} // separate RTT baselines for different destinations
				}
				if ok {
					quality.target = target
				}
				quality.update(rtt, ok)
				s.probeRevision[j.f]++
				j.sl.probeSequence[j.f]++
				if ok {
					j.sl.state[j.f], j.sl.downUntil[j.f] = stateUp, time.Time{}
				} else if received == j.sl.bytesIn[j.f].Load() && (j.sl.state[j.f] != stateUp || quality.failStreak >= 2) {
					if j.sl.state[j.f] == stateUp {
						j.sl.closeOutbound(j.f)
					}
					j.sl.state[j.f] = stateDown
				}
			}()
		}
	}
}

// probeDue returns the (slot, family) pairs that need a probe now and marks them in flight.
func (s *Scheduler) probeDue() []probeJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	var due []probeJob
	for _, sl := range s.slots {
		if !sl.present {
			continue
		}
		for _, f := range []Family{Fam4, Fam6} {
			if sl.ip(f) == nil || sl.probing[f].Load() {
				continue
			}
			every := probeEveryUp
			if s.game {
				every = 3 * time.Second
			}
			switch sl.state[f] {
			case stateUnknown:
				every = 0
			case stateDown:
				every = probeEveryDown
			}
			if now.Sub(sl.lastProbe[f]) >= every {
				sl.lastProbe[f] = now
				sl.probing[f].Store(true)
				due = append(due, probeJob{sl, f, sl.ip(f)})
			}
		}
	}
	return due
}
