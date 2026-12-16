package engine

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"

	"net-merge/internal/nics"
)

func TestTCPFailoverPinScopedExpiresAndNotifies(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("A", "127.0.0.2", 1), nic("B", "127.0.0.3", 0.1)})
	a, b := s.slots[0], s.slots[1]
	s.SetState(a, Fam4, true)
	s.SetState(b, Fam4, true)
	now := time.Now()
	s.now = func() time.Time { return now }

	notices := s.RouteFailovers()
	target := newTCPEndpoint("Example.test.", 443)
	for range 2 {
		s.rememberTCP(target, Fam4, []*Slot{a}, b, b.ip(Fam4))
	}
	select {
	case event := <-notices:
		if event.Failed != "A" || event.Working != "B" || event.Destination != "example.test:443" {
			t.Fatalf("unexpected notice: %+v", event)
		}
	default:
		t.Fatal("no confirmed failover notice")
	}
	select {
	case <-notices:
		t.Fatal("duplicate notice")
	default:
	}

	check := func(k tcpEndpoint, want *Slot) {
		t.Helper()
		got := s.acquireRoute(Fam4, nil, false, netip.Addr{}, k)
		if got != want {
			t.Fatalf("%s selected %v, want %s", k, got, want.Name)
		}
		s.Release(got)
	}
	check(newTCPEndpoint("example.test", 443), b)
	check(newTCPEndpoint("example.test", 80), a)
	check(newTCPEndpoint("other.test", 443), a)
	s.SetState(b, Fam4, false)
	check(target, a)
	s.SetState(b, Fam4, true)
	now = now.Add(destinationPinTTL)
	check(target, a)
}

func TestTCPFailoverRechecksBeforeExtendingPin(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("primary", "127.0.0.2", 3), nic("secondary", "127.0.0.3", 1)})
	a, b := s.slots[0], s.slots[1]
	now := time.Now()
	s.now = func() time.Time { return now }
	target := newTCPEndpoint("203.0.113.1", 443)
	s.rememberTCP(target, Fam4, []*Slot{a}, b, b.ip(Fam4))
	now = now.Add(destinationPinTTL)
	if got := s.acquireRoute(Fam4, nil, false, netip.Addr{}, target); got != a {
		t.Fatal("expired preference prevented retesting the primary")
	}
	s.Release(a)
	s.rememberTCP(target, Fam4, []*Slot{a}, b, b.ip(Fam4))
	if pin := s.tcpPins[target]; !pin.expires.Equal(now.Add(destinationRepeatTTL)) {
		t.Fatal("recently confirmed repeated failure did not extend the preference")
	}
}

func TestSlowHandshakeUsesOtherAdapterWithoutPinningProxy(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("primary", "127.0.0.2", 10), nic("backup", "127.0.0.3", 1)})
	a, b := s.slots[0], s.slots[1]
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stopped := make(chan struct{})
	client, peer := net.Pipe()
	defer peer.Close()
	dial := func(d *net.Dialer, ctx context.Context, network, addr string) (net.Conn, error) {
		if d.LocalAddr.(*net.TCPAddr).IP.Equal(a.ip(Fam4)) {
			<-ctx.Done()
			close(stopped)
			return nil, ctx.Err()
		}
		return client, nil
	}
	conn, sl, f, err := NewBalancer(s).dialTCP(ctx, "example.test", 443, dial, 5*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	defer s.ReleaseFor(sl, f)
	if sl != b {
		t.Fatal("slow primary selected")
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("unused attempt still running")
	}
	if _, pinned := s.tcpPins[newTCPEndpoint("example.test", 443)]; pinned {
		t.Fatal("handshake latency alone pinned every new proxy connection")
	}
}

func TestRemovingAdapterClosesOnlyItsTUNConnections(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	first, second := nic("one", "127.0.0.1", 1), nic("two", "127.0.0.2", 1)
	s := NewScheduler([]nics.Nic{first, second})
	for _, sl := range s.slots {
		conn, err := net.Dial("tcp4", listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		tcp := conn.(*net.TCPConn)
		defer tcp.Close()
		sl.outbound[Fam4] = map[*net.TCPConn]struct{}{tcp: {}}
	}
	a, b := s.slots[0], s.slots[1]
	s.Update([]nics.Nic{second})
	if len(a.outbound[Fam4]) != 0 || len(b.outbound[Fam4]) != 1 {
		t.Fatal("wrong connections invalidated")
	}
}

func TestAdapterRemovalUnblocksUDPReader(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("adapter", "127.0.0.1", 1)})
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	s.slots[0].udpOutbound[Fam4] = map[net.PacketConn]struct{}{pc: {}}
	done := make(chan error, 1)
	go func() { var packet [1]byte; _, _, err := pc.ReadFrom(packet[:]); done <- err }()
	s.Update(nil)
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("unexpected read result: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("reader still blocked after adapter removal")
	}
}
