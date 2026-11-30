package main

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// A session snapshot is shared by browser policy, HTTPS broker and Java deployment.
// This is browser-level policy, not OS containment of applets.
type customJavaSite struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Origin    string `json:"origin"`
	Exception bool   `json:"exception"`
}

var javaDNS = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

func customJavaOrigin(raw string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" || u.Fragment != "" || u.Port() != "" || net.ParseIP(u.Hostname()) != nil || u.Host != strings.ToLower(u.Host) || !javaDNS.MatchString(u.Host) || len(u.Host) > 253 || strings.ContainsAny(raw, " \r\n\t\\") {
		return "", errors.New("Java sites require an HTTPS URL with a lowercase DNS host and default port")
	}
	// Keep the original UJP origin rules authoritative, even for a custom URL.
	if u.Host == "etax-fl.ujp.gov.mk" || u.Host == "e-ujp.ujp.gov.mk" {
		return "", errors.New("Use the existing UJP shortcuts for institutional Java")
	}
	return "https://" + u.Host, nil
}
func customJavaSites(s completionSettings) []customJavaSite {
	out := []customJavaSite{}
	for _, p := range s.Shortcuts {
		if p.Enabled && p.UseJava {
			if origin, e := customJavaOrigin(p.URL); e == nil {
				out = append(out, customJavaSite{p.ID, p.URL, origin, p.JavaException})
			}
		}
	}
	return out
}
func customJavaAuthority(authority string, sites []customJavaSite) (string, error) {
	if host, e := pageTunnelHost(authority); e == nil {
		return host, nil
	}
	for _, s := range sites {
		host := strings.TrimPrefix(s.Origin, "https://")
		if authority == host+":443" {
			return host, nil
		}
	}
	return "", errors.New("unapproved HTTPS authority")
}
