package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// Candidate transport only. Do not attach until plugin and navigation policy
// evidence passes. This tunnel does not terminate or validate browser TLS.
func pageTunnelHost(authority string) (string, error) {
	switch authority {
	case "etax-fl.ujp.gov.mk:443":
		return "etax-fl.ujp.gov.mk", nil
	case "e-ujp.ujp.gov.mk:443":
		return "e-ujp.ujp.gov.mk", nil
	default:
		return "", errors.New("unapproved HTTPS authority")
	}
}

var excludedIPv4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

func publicPortalIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, prefix := range excludedIPv4 {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
func pageTunnel(w http.ResponseWriter, r *http.Request) {
	pageTunnelForSites(w, r, nil)
}
func pageTunnelForSites(w http.ResponseWriter, r *http.Request, sites []customJavaSite) {
	if r.Method != "CONNECT" || r.Host != r.RequestURI || r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		http.Error(w, "CONNECT only", 403)
		return
	}
	host, e := customJavaAuthority(r.RequestURI, sites)
	if e != nil {
		log.Print("PAGE_CONNECT_DENIED reason=authority")
		http.Error(w, "destination denied", 403)
		return
	}
	log.Printf("PAGE_CONNECT_REQUEST host=%s port=443", host)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if e != nil || len(ips) == 0 {
		http.Error(w, "DNS failed", 502)
		return
	}
	for _, ip := range ips {
		if !publicPortalIP(ip) {
			http.Error(w, "DNS address denied", 403)
			return
		}
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	upstream, e := d.DialContext(r.Context(), "tcp", netip.AddrPortFrom(ips[0].Unmap(), 443).String())
	if e != nil {
		http.Error(w, "origin connection failed", 502)
		return
	}
	servePageRelay(w, upstream, host)
}

func servePageRelay(w http.ResponseWriter, upstream net.Conn, host string) {
	defer upstream.Close()
	log.Printf("PAGE_CONNECT_ESTABLISHED host=%s", host)
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "tunnel unavailable", 503)
		return
	}
	client, b, e := hj.Hijack()
	if e != nil {
		return
	}
	defer client.Close()
	deadline := time.Now().Add(2 * time.Minute)
	_ = upstream.SetDeadline(deadline)
	_ = client.SetDeadline(deadline)
	if _, e = b.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); e != nil {
		return
	}
	if e = b.Flush(); e != nil {
		return
	}
	start := time.Now()
	up, down, reason := relayPageStreams(client, b, upstream)
	log.Printf("PAGE_CONNECT_SUMMARY host=%s sent=%d received=%d close=%s elapsed_ms=%d", host, up, down, reason, time.Since(start).Milliseconds())
}
func relayPageStreams(client net.Conn, buffered *bufio.ReadWriter, upstream net.Conn) (int64, int64, string) {
	type result struct {
		n   int64
		err error
	}
	done := make(chan result, 1)
	half := func(c net.Conn) {
		if x, ok := c.(interface{ CloseWrite() error }); ok {
			_ = x.CloseWrite()
		}
	}
	stop := func() { _ = client.SetDeadline(time.Now()); _ = upstream.SetDeadline(time.Now()) }
	go func() {
		n, e := io.Copy(upstream, buffered)
		if e != nil {
			stop()
		} else {
			half(upstream)
		}
		done <- result{n, e}
	}()
	n, e := io.Copy(client, upstream)
	if e != nil {
		stop()
	} else {
		half(client)
	}
	r := <-done
	reason := "eof"
	if e != nil || r.err != nil {
		reason = "stream-error-or-deadline"
	}
	return r.n, n, reason
}
