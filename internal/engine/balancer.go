package engine

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"net-merge/internal/nics"
)

// Balancer dials outbound flows through the Scheduler. Front-ends (SOCKS5 now, TUN later)
// only call DialTCP and Relay, so the balancing logic lives in one place.
type Balancer struct {
	S              *Scheduler
	ConnectTimeout time.Duration
	FailCooldown   time.Duration
	v6mode         atomic.Int32
}

// V6Mode decides what happens to IPv6 flows entering the TUN.
type V6Mode int32

const (
	// V6Auto balances IPv6 only when every adapter has it. When adapters differ, IPv6 flows are
	// refused so apps fall back to IPv4, which spreads over all adapters. (Apps that prefer IPv6
	// would otherwise funnel onto the few adapters that have it.)
	V6Auto V6Mode = iota
	// V6On always allows IPv6, balanced across the adapters that have it.
	V6On
	// V6Off refuses IPv6 entirely.
	V6Off
)

func ParseV6Mode(s string) (V6Mode, bool) {
	switch s {
	case "auto":
		return V6Auto, true
	case "on":
		return V6On, true
	case "off":
		return V6Off, true
	}
	return V6Auto, false
}

func (b *Balancer) SetV6Mode(m V6Mode) { b.v6mode.Store(int32(m)) }
func (b *Balancer) V6Mode() V6Mode     { return V6Mode(b.v6mode.Load()) }

// V6Allowed is consulted for every new IPv6 flow.
func (b *Balancer) V6Allowed() bool {
	switch b.V6Mode() {
	case V6Off:
		return false
	case V6On:
		return b.S.V6Usable()
	}
	return b.S.V6CoversAll()
}

// V6State describes the current IPv6 behaviour for `status` and the tray.
func (b *Balancer) V6State() string {
	switch b.V6Mode() {
	case V6Off:
		return "off (refused, apps use IPv4)"
	case V6On:
		return "on (balanced over the adapters that have IPv6)"
	}
	if b.S.V6CoversAll() {
		return "auto: balanced (every adapter has IPv6)"
	}
	return "auto: refused, apps fall back to IPv4 so every adapter is used (not every adapter has IPv6)"
}

func NewBalancer(s *Scheduler) *Balancer {
	return &Balancer{S: s, ConnectTimeout: 8 * time.Second, FailCooldown: 15 * time.Second}
}

// Windows socket error codes; the portable syscall.E* constants don't match them on Windows.
const (
	wsaeAddrNotAvail syscall.Errno = 10049
	wsaeNetDown      syscall.Errno = 10050
	wsaeNetUnreach   syscall.Errno = 10051
	wsaeTimedOut     syscall.Errno = 10060
	wsaeConnRefused  syscall.Errno = 10061
	wsaeHostUnreach  syscall.Errno = 10065
)

// SOCKS5 reply codes (also used as the generic failure reason).
const (
	repOK              = 0x00
	repFailure         = 0x01
	repNetUnreachable  = 0x03
	repHostUnreachable = 0x04
	repRefused         = 0x05
	repCmdUnsupported  = 0x07
	repAtypUnsupported = 0x08
)

type dialClass struct {
	rep      byte
	retry    bool // worth trying another NIC
	linkDown bool // this NIC itself is broken: sideline it
}

func classify(err error) dialClass {
	is := func(wsa, std syscall.Errno) bool { return errors.Is(err, wsa) || errors.Is(err, std) }
	var dns *net.DNSError
	var ne net.Error
	switch {
	case errors.As(err, &dns):
		return dialClass{rep: repHostUnreachable}
	case is(wsaeAddrNotAvail, syscall.EADDRNOTAVAIL), is(wsaeNetDown, syscall.ENETDOWN):
		return dialClass{rep: repNetUnreachable, retry: true, linkDown: true}
	case is(wsaeNetUnreach, syscall.ENETUNREACH):
		return dialClass{rep: repNetUnreachable, retry: true}
	case is(wsaeHostUnreach, syscall.EHOSTUNREACH), is(wsaeTimedOut, syscall.ETIMEDOUT):
		return dialClass{rep: repHostUnreachable, retry: true}
	case is(wsaeConnRefused, syscall.ECONNREFUSED):
		return dialClass{rep: repRefused, retry: true}
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return dialClass{rep: repHostUnreachable, retry: true}
	}
	return dialClass{rep: repFailure}
}

// DialTCP connects to host:port over one NIC, retrying another adapter after a retryable failure.
// On success the caller owns the returned slot and must Relay or Release it.
func (b *Balancer) DialTCP(ctx context.Context, host string, port int) (net.Conn, *Slot, Family, error) {
	return b.dialTCP(ctx, host, port, (*net.Dialer).DialContext, 400*time.Millisecond)
}

func (b *Balancer) dialTCP(ctx context.Context, host string, port int, dial func(*net.Dialer, context.Context, string, string) (net.Conn, error), delay time.Duration) (net.Conn, *Slot, Family, error) {
	// The destination's family decides which NIC address is used; a host name stays IPv4.
	f, network := Fam4, "tcp4"
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		f, network = Fam6, "tcp6"
	}
	tried := map[string]struct{}{}
	endpoint := newTCPEndpoint(host, port)
	var failed []*Slot
	rep := byte(repFailure)
	var lastErr error = errors.New("no usable network adapter")
	if f == Fam6 {
		rep, lastErr = repNetUnreachable, errors.New("no usable IPv6 adapter")
	}
	type attempt struct {
		conn   net.Conn
		link   *Slot
		source net.IP
		err    error
	}
	dialCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan attempt)
	active := 0
	var primary *Slot
	start := func() bool {
		link := b.S.acquireRoute(f, tried, false, netip.Addr{}, endpoint)
		if link == nil {
			return false
		}
		tried[link.key] = struct{}{}
		if primary == nil {
			primary = link
		}
		active++
		source := link.ip(f)
		go func() {
			var conn net.Conn
			var err error
			if source == nil {
				err = syscall.EADDRNOTAVAIL
			} else {
				d := net.Dialer{LocalAddr: &net.TCPAddr{IP: source}, Control: nics.ForceEgress(link.Index, f == Fam6), Timeout: b.ConnectTimeout, KeepAliveConfig: net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}}
				conn, err = dial(&d, dialCtx, network, net.JoinHostPort(host, strconv.Itoa(port)))
			}
			select {
			case results <- attempt{conn, link, source, err}:
			case <-dialCtx.Done():
				if conn != nil {
					conn.Close()
				}
				b.S.ReleaseFor(link, f)
			}
		}()
		return true
	}
	start()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	for active > 0 {
		select {
		case <-ctx.Done():
			return nil, nil, f, &dialError{rep: repFailure, err: ctx.Err()}
		case <-timer.C:
			if active < 2 {
				start()
			}
		case r := <-results:
			active--
			if r.err == nil {
				if len(failed) > 0 || r.link != primary {
					b.S.rememberTCP(endpoint, f, failed, r.link, r.source)
				}
				return r.conn, r.link, f, nil
			}
			b.S.ReleaseFor(r.link, f)
			c := classify(r.err)
			if c.linkDown {
				b.S.Fail(r.link, f, b.FailCooldown)
			}
			rep, lastErr = c.rep, r.err
			if c.retry && ctx.Err() == nil {
				failed = append(failed, r.link)
				start()
			}
		}
	}
	return nil, nil, f, &dialError{rep: rep, err: lastErr}
}

type dialError struct {
	rep byte
	err error
}

func (e *dialError) Error() string { return e.err.Error() }
func (e *dialError) Unwrap() error { return e.err }

var bufPool = sync.Pool{New: func() any { b := make([]byte, 128<<10); return &b }}

// Relay copies both directions until both sides finish, counting bytes on the slot, then
// closes both conns and releases the slot. Half-close is honoured so request/response
// protocols that shut down their write side still receive the reply.
func Relay(client, upstream net.Conn, sl *Slot, f Family, s *Scheduler) {
	activity := s.track(sl, f)
	var wg sync.WaitGroup
	var once sync.Once
	release := func() {
		once.Do(func() {
			s.untrack(sl, f, activity)
			s.ReleaseFor(sl, f)
		})
	} // at the first half-close, see slotConn
	wg.Add(1)
	go func() {
		defer wg.Done()
		pump(upstream, client, &sl.bytesOut[f], sl, false, activity)
		release()
	}()
	pump(client, upstream, &sl.bytesIn[f], sl, true, activity)
	release()
	wg.Wait()
	client.Close()
	upstream.Close()
}

func pump(dst, src net.Conn, counter *atomic.Int64, sl *Slot, down bool, activity *flowActivity) {
	bp := bufPool.Get().(*[]byte)
	defer bufPool.Put(bp)
	buf := *bp
	for {
		n, err := src.Read(buf)
		if n > 0 {
			activity.bytes.Add(int64(n))
			counter.Add(int64(n))
			if _, werr := sl.writePaced(dst, buf[:n], down); werr != nil {
				dst.Close()
				src.Close()
				return
			}
		}
		if err != nil {
			if err == io.EOF {
				if cw, ok := dst.(interface{ CloseWrite() error }); ok {
					cw.CloseWrite()
				} else {
					dst.Close()
				}
			} else {
				dst.Close()
				src.Close()
			}
			return
		}
	}
}
