package crawler

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
	"syscall"

	"golang.org/x/net/publicsuffix"
)

var (
	errPrivateAddress = errors.New("this address is private and cannot be crawled")
	carrierNAT        = netip.MustParsePrefix("100.64.0.0/10")
	benchmarkNetwork  = netip.MustParsePrefix("198.18.0.0/15")
	nat64Network      = netip.MustParsePrefix("64:ff9b::/96")
	reservedNetwork   = netip.MustParsePrefix("240.0.0.0/4")
)

func ParseURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return nil, errors.New("enter a full address that starts with http:// or https://")
	}
	if parsed.User != nil {
		return nil, errors.New("the address must not contain a username or password")
	}
	if port := parsed.Port(); port != "" && port != "80" && port != "443" {
		return nil, errors.New("only the standard web ports are supported")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if ip, err := netip.ParseAddr(host); err == nil && !publicAddress(ip) {
		return nil, errPrivateAddress
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || !strings.ContainsAny(host, ".:") {
		return nil, errPrivateAddress
	}
	parsed.Fragment = ""
	return parsed, nil
}

func SiteDomain(address *url.URL) string {
	host := strings.ToLower(address.Hostname())
	if domain, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return domain
	}
	return host
}

func rejectPrivateAddress(_, address string, _ syscall.RawConn) error {
	target, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !publicAddress(target.Addr()) {
		return errPrivateAddress
	}
	return nil
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() &&
		!ip.IsPrivate() &&
		!carrierNAT.Contains(ip) &&
		!benchmarkNetwork.Contains(ip) &&
		!nat64Network.Contains(ip) &&
		!reservedNetwork.Contains(ip)
}
