// SSRF: a "fetch this URL for me" feature (webhooks, link previews, image
// imports) can be aimed at internal addresses like the cloud metadata
// service. Check the IP actually being dialed, after DNS resolution, so
// DNS tricks and redirects can't bypass it.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

var errBlocked = errors.New("destination not allowed")

func allowed(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast()
}

// safeClient refuses to connect to private, loopback and link-local IPs.
func safeClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !allowed(ap.Addr()) {
				return fmt.Errorf("%w: %s", errBlocked, address)
			}
			return nil
		},
	}
	return &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{DialContext: dialer.DialContext},
	}
}

func main() {
	for _, s := range []string{"169.254.169.254", "10.0.0.5", "127.0.0.1", "::1", "192.168.1.1", "93.184.215.14"} {
		fmt.Printf("%-16s allowed=%v\n", s, allowed(netip.MustParseAddr(s)))
	}

	// The cloud metadata endpoint: the classic SSRF target for stealing credentials.
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "http://169.254.169.254/latest/meta-data/", nil)
	_, err := safeClient().Do(req)
	fmt.Println("fetch metadata:", errors.Is(err, errBlocked), "→", err)
}
