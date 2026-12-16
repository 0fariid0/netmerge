package engine

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"net-merge/internal/nics"
)

func TestSmartLearnsDirectionAndPrefersSpareCapacity(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("fast-download", "127.0.0.2", 1), nic("fast-upload", "127.0.0.3", 1)})
	s.SetAuto(true)
	a, b := s.slots[0], s.slots[1]
	a.capacity[Fam4][0].estimate, a.capacity[Fam4][1].estimate = 100*bytesPerMbit, 3*bytesPerMbit
	b.capacity[Fam4][0].estimate, b.capacity[Fam4][1].estimate = 30*bytesPerMbit, 40*bytesPerMbit
	a.rateIn[Fam4] = 4 * bytesPerMbit
	if got := s.Acquire(nil); got != a {
		t.Fatal("download-heavy traffic should favor the faster download link")
	}
	s.Release(a)
	a.linkRateIn = 97 * bytesPerMbit // traffic outside NetMerge is using the fast link
	a.actF[Fam4].Store(1)
	a.active.Store(1)
	if got := s.Acquire(nil); got != b {
		t.Fatal("an already busy download link should yield to spare capacity")
	}
	s.Release(b)
	s.Release(a)
	a.linkRateIn, a.rateIn[Fam4] = 0, 0
	b.rateOut[Fam4] = 2 * bytesPerMbit
	if got := s.Acquire(nil); got != b {
		t.Fatal("upload-heavy traffic should favor the faster upload link")
	}
	s.Release(b)
}

func TestCapacityReactsToSustainedSlowdownAndIgnoresIdle(t *testing.T) {
	d := directionCapacity{estimate: 100 * bytesPerMbit}
	d.sample(0, 5, true)
	if d.estimate != 100*bytesPerMbit {
		t.Fatal("idle traffic changed the estimate")
	}
	d.sample(35*bytesPerMbit, 1, true)
	if d.estimate < 90*bytesPerMbit {
		t.Fatal("a single low sample caused a sharp drop")
	}
	for range 5 {
		d.sample(35*bytesPerMbit, 1, true)
	}
	if d.estimate > 65*bytesPerMbit {
		t.Fatal("sustained slowdown did not lower the estimate")
	}
}

func TestUDPAssociationAccountsForLifetime(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("loopback", "127.0.0.1", 1)})
	pc, err := NewBalancer(s).ListenUDP(context.Background(), Fam4, 443, netip.MustParseAddr("127.0.0.1"))
	if err != nil {
		t.Fatal(err)
	}
	sl := s.slots[0]
	if sl.active.Load() != 1 || len(sl.flows[Fam4]) != 1 {
		t.Fatal("live UDP association is not counted")
	}
	s.Tick(flowIdleAfter)
	if sl.busy(Fam4) != 0 {
		t.Fatal("idle UDP association counted as busy")
	}
	pc.Close()
	pc.Close()
	if sl.active.Load() != 0 || sl.idleCount[Fam4] != 0 {
		t.Fatal("closing the association should release its counters exactly once")
	}
}

func TestFastDownloadKeepsSlowLinkForUsefulOverflow(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("fast", "127.0.0.2", 1), nic("slow", "127.0.0.3", 1)})
	s.SetDistribution("fast-download")
	fast, slow := s.slots[0], s.slots[1]
	fast.capacity[Fam4][0].estimate = 100 * bytesPerMbit
	slow.capacity[Fam4][0].estimate = 5 * bytesPerMbit
	for _, load := range []float64{0, 60, 91} {
		fast.linkRateIn = load * bytesPerMbit
		if got := s.Acquire(nil); got != fast {
			t.Fatalf("fast link at %.0f Mbps should still have room", load)
		}
		s.Release(fast)
	}
	fast.linkRateIn = 99 * bytesPerMbit
	if got := s.Acquire(nil); got != slow {
		t.Fatal("useful spare capacity on the slower link should be used under load")
	}
	s.Release(slow)
	slow.linkRateIn = 4.99 * bytesPerMbit
	if got := s.Acquire(nil); got != fast {
		t.Fatal("slow link with no useful headroom should not receive overflow")
	}
	s.Release(fast)
	s.SetState(fast, Fam4, false)
	s.SetState(slow, Fam4, true)
	if got := s.Acquire(nil); got != slow {
		t.Fatal("healthy slow link must still be used when the primary fails")
	}
	s.Release(slow)
}

func TestFastDownloadLearnsStrongerUnmeasuredLink(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("measured-slow", "127.0.0.2", 1), nic("unmeasured-fast", "127.0.0.3", 1)})
	s.SetDistribution("fast-download")
	slow, fast := s.slots[0], s.slots[1]
	slow.capacity[Fam4][0].estimate = 5 * bytesPerMbit
	for range 7 {
		if got := s.Acquire(nil); got != slow {
			t.Fatal("measured link should get the non-exploratory traffic")
		}
		s.Release(slow)
	}
	if got := s.Acquire(nil); got != fast {
		t.Fatal("unmeasured link never received a chance to demonstrate capacity")
	}
	s.Release(fast)

	fast.bytesIn[Fam4].Add(100 * bytesPerMbit)
	s.Tick(time.Second)
	if fast.capacity[Fam4][0].estimate > 0 {
		t.Fatal("one sample should not establish stable capacity")
	}
	fast.bytesIn[Fam4].Add(100 * bytesPerMbit)
	s.Tick(time.Second)
	s.Tick(time.Second) // transfer is done
	if got := s.Acquire(nil); got != fast {
		t.Fatal("learned stronger link should be preferred once it has capacity")
	}
	s.Release(fast)
}

func TestDistributionPoliciesOnTheSameUnequalLinks(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("USB", "127.0.0.2", 1), nic("Wi-Fi", "127.0.0.3", 1)})
	s.SetAuto(true)
	usb, wifi := s.slots[0], s.slots[1]
	usb.capacity[Fam4][0].estimate, usb.capacity[Fam4][1].estimate = 100*bytesPerMbit, 2*bytesPerMbit
	wifi.capacity[Fam4][0].estimate, wifi.capacity[Fam4][1].estimate = 5*bytesPerMbit, 40*bytesPerMbit
	usb.quality[Fam4] = linkQuality{rtt: 40 * time.Millisecond, jitter: 24 * time.Millisecond, sampled: true}
	wifi.quality[Fam4] = linkQuality{rtt: 32 * time.Millisecond, jitter: 2 * time.Millisecond, sampled: true}
	wifi.rateOut[Fam4] = 2 * bytesPerMbit

	check := func(want *Slot, latencySensitive bool) {
		t.Helper()
		got := s.acquireFor(Fam4, nil, latencySensitive)
		if got != want {
			t.Fatalf("got %v, want %s", got, want.Name)
		}
		s.Release(got)
	}
	s.SetDistribution("smart")
	check(wifi, false)
	s.SetDistribution("round-robin")
	check(usb, false)
	check(wifi, false)
	check(usb, false)
	s.SetDistribution("game")
	check(wifi, true)
	wifi.lastGame.Store(s.now().UnixNano())
	check(usb, false)
	s.SetDistribution("fast-download")
	check(usb, false)
	usb.linkRateIn = 99 * bytesPerMbit
	check(wifi, false)
}

func TestFastDownloadWithoutMeasurementsSamplesOtherLinks(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("USB", "127.0.0.2", 10), nic("Wi-Fi", "127.0.0.3", 1)})
	s.SetDistribution("fast-download")
	for _, want := range []*Slot{s.slots[0], s.slots[1]} {
		got := s.Acquire(nil)
		if got != want {
			t.Fatalf("got %v, want a sample on %s", got, want.Name)
		}
		s.Release(got)
	}
}

func TestUploadStartsBeforeCapacityIsLearned(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("Ethernet", "127.0.0.2", 1), nic("Wi-Fi", "127.0.0.3", 1)})
	s.SetAuto(true)
	a, b := s.slots[0], s.slots[1]
	a.capacity[Fam4][0].estimate = 2 * bytesPerMbit
	b.capacity[Fam4][0].estimate = 100 * bytesPerMbit
	b.rateOut[Fam4] = bytesPerMbit
	p := measureDemand(s.slots, Fam4)
	if p.share(a, Fam4) < 0.6*p.share(b, Fam4) {
		t.Fatal("unmeasured upload was routed by download history")
	}
	a.capacity[Fam4][1].estimate = 20 * bytesPerMbit
	b.capacity[Fam4][1].estimate = bytesPerMbit
	b.rateOut[Fam4] = 0.9 * bytesPerMbit
	count := 0
	for range 100 {
		sl := s.Acquire(nil)
		if sl == a {
			count++
		}
		s.Release(sl)
	}
	if count < 75 || count == 100 {
		t.Fatalf("unexpected fast-upload share %d", count)
	}
}
