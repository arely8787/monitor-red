package monitoring

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"

	"monitor-red/backend/internal/devices"
)

func TestRequestDestinations(t *testing.T) {
	ctx := context.Background()
	closed, err := NewPolicy("", "", "443", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := closed.resolve(ctx, "192.0.2.50"); !errors.Is(err, errDestination) {
		t.Fatal("an empty list did not deny monitoring")
	}
	policy, err := NewPolicy("10.0.0.0/8,169.254.0.0/16,fd00::/8,127.0.0.0/8,100.64.0.0/10,168.63.129.0/24", "10.20.30.0/24", "443,8443", []string{"postgres.fixture", "10.4.5.6"})
	if err != nil {
		t.Fatal(err)
	}
	policy.interfaceAddrs = func() ([]net.Addr, error) { return nil, nil }
	policy.lookup = func(_ context.Context, _ string, host string) ([]netip.Addr, error) {
		switch host {
		case "postgres.fixture":
			return []netip.Addr{netip.MustParseAddr("10.4.5.7")}, nil
		case "mixed.fixture":
			return []netip.Addr{netip.MustParseAddr("10.44.33.12"), netip.MustParseAddr("169.254.169.254")}, nil
		default:
			return nil, errors.New("unexpected DNS lookup")
		}
	}
	for _, host := range []string{"169.254.169.254", "fd00:ec2::254", "::ffff:169.254.169.254", "127.0.0.1", "100.100.100.200", "168.63.129.16", "10.20.30.9", "10.4.5.6", "10.4.5.7", "postgres.fixture", "mixed.fixture", "192.0.2.50"} {
		if _, err := policy.resolve(ctx, host); !errors.Is(err, errDestination) {
			t.Errorf("%s was not denied", host)
		}
	}
	if ip, err := policy.resolve(ctx, "10.44.33.12"); err != nil || ip.String() != "10.44.33.12" {
		t.Fatal("authorized IP rejected")
	}
	for _, value := range []string{"", "5432", "6379", "65536"} {
		if _, err := NewPolicy("", "", value, nil); err == nil {
			t.Errorf("accepted invalid port list %q", value)
		}
	}
	if result := NewProber(policy, nil, 0).Test(ctx, devices.ProbeTarget{Method: "restconf", Host: "10.44.33.12", RESTCONF: devices.RESTCONF{Port: 444}}); result.Code != "destination_denied" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestSameDeviceProbeIsExcluded(t *testing.T) {
	policy, err := NewPolicy("192.0.2.0/24", "", "443", nil)
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	policy.lookup = func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	prober := NewProber(policy, nil, time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	target := devices.ProbeTarget{DeviceID: 42, Host: "fixture.example.test", Method: "ping"}
	done := make(chan struct{})
	go func() { defer close(done); prober.Test(ctx, target) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("first probe did not start")
	}
	if got := prober.Test(t.Context(), target); got.Code != "busy" {
		t.Fatalf("got %s", got.Code)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("first probe did not stop")
	}
}
