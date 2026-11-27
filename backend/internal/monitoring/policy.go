package monitoring

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

var errDestination = errors.New("destino fuera de la política de monitoreo")

type lookupIP func(context.Context, string, string) ([]netip.Addr, error)

type Policy struct {
	allowed, denied []netip.Prefix
	ports           map[int]bool
	protectedHosts  []string
	interfaceAddrs  func() ([]net.Addr, error)
	lookup          lookupIP
}

func NewPolicy(allowed, denied, ports string, protectedHosts []string) (*Policy, error) {
	allow, err := parseNetworks(allowed)
	if err != nil {
		return nil, errors.New("MONITOR_ALLOWED_CIDRS contiene una red inválida")
	}
	deny, err := parseNetworks(denied)
	if err != nil {
		return nil, errors.New("MONITOR_DENIED_CIDRS contiene una red inválida")
	}
	p := &Policy{allowed: allow, denied: deny, ports: make(map[int]bool), protectedHosts: protectedHosts, lookup: net.DefaultResolver.LookupNetIP, interfaceAddrs: net.InterfaceAddrs}
	for _, value := range strings.Split(ports, ",") {
		port, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || port < 1 || port > 65535 || reservedPort(port) {
			return nil, errors.New("MONITOR_RESTCONF_PORTS contiene un puerto inválido o reservado")
		}
		p.ports[port] = true
	}
	return p, nil
}

func reservedPort(port int) bool {
	switch port {
	case 22, 25, 53, 80, 2375, 2376, 2379, 2380, 3306, 5432, 6379, 10250, 10257, 10259, 11211, 27017:
		return true
	}
	return false
}

func parseNetworks(value string) ([]netip.Prefix, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var networks []netip.Prefix
	for _, item := range strings.Split(value, ",") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(item))
		if err != nil || prefix.Bits() == 0 || prefix.Addr().Is4In6() {
			return nil, errDestination
		}
		networks = append(networks, prefix.Masked())
	}
	return networks, nil
}

var reservedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("100.100.100.200/32"),
	netip.MustParsePrefix("168.63.129.16/32"),
	netip.MustParsePrefix("192.0.0.192/32"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fd00:ec2::254/128"),
}

func within(networks []netip.Prefix, ip netip.Addr) bool {
	for _, p := range networks {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func (p *Policy) lookupHost(ctx context.Context, host string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip.Unmap()}, nil
	}
	return p.lookup(ctx, "ip", host)
}

// Return an address only after every DNS answer has been validated. The caller
// dials this address directly, so a subsequent lookup cannot change the peer.
func (p *Policy) resolve(ctx context.Context, host string) (netip.Addr, error) {
	if len(p.allowed) == 0 || host == "" {
		return netip.Addr{}, errDestination
	}
	for _, protected := range p.protectedHosts {
		if strings.EqualFold(strings.TrimSuffix(host, "."), strings.TrimSuffix(protected, ".")) {
			return netip.Addr{}, errDestination
		}
	}
	addrs, err := p.lookupHost(ctx, host)
	if err != nil {
		return netip.Addr{}, err
	}
	if len(addrs) == 0 {
		return netip.Addr{}, errDestination
	}
	for _, addr := range addrs {
		ip := addr.Unmap()
		if !ip.IsGlobalUnicast() || ip.Zone() != "" || within(reservedNetworks, ip) || within(p.denied, ip) || !within(p.allowed, ip) {
			return netip.Addr{}, errDestination
		}
	}
	ifaces, err := p.interfaceAddrs()
	if err != nil {
		return netip.Addr{}, err
	}
	protectedAddrs := make(map[netip.Addr]bool, len(ifaces))
	for _, iface := range ifaces {
		if prefix, err := netip.ParsePrefix(iface.String()); err == nil {
			protectedAddrs[prefix.Addr().Unmap()] = true
		}
	}
	for _, host := range p.protectedHosts {
		if host == "" || strings.HasPrefix(host, "/") {
			continue
		}
		ips, err := p.lookupHost(ctx, host)
		if err != nil || len(ips) == 0 {
			return netip.Addr{}, errDestination
		}
		for _, ip := range ips {
			protectedAddrs[ip.Unmap()] = true
		}
	}
	for _, addr := range addrs {
		if protectedAddrs[addr.Unmap()] {
			return netip.Addr{}, errDestination
		}
	}
	return addrs[0].Unmap(), nil
}
