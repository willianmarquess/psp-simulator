package simulator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WebhookPolicy restricts outbound callbacks to explicitly configured hostnames.
// HTTP is available only when deliberately enabled for local test gateways.
type WebhookPolicy struct {
	Hosts     []string
	AllowHTTP bool
}

// ValidateURL rejects unconfigured hosts, credentials and unsafe URL forms.
func (p WebhookPolicy) ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && !(p.AllowHTTP && u.Scheme == "http")) {
		return ErrInvalid
	}
	for _, host := range p.Hosts {
		if host != "" && strings.EqualFold(host, u.Hostname()) {
			return nil
		}
	}
	return ErrInvalid
}

// Send delivers an official-shaped callback, appending /pix to webhookUrl.
// Redirects, proxies and link-local destinations are deliberately disabled.
func (p WebhookPolicy) Send(ctx context.Context, destination string, data []byte, eventID string) error {
	if err := p.ValidateURL(destination); err != nil {
		return err
	}
	u, err := url.Parse(destination)
	if err != nil {
		return err
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/pix"
	u.RawPath = ""
	dialer := net.Dialer{Timeout: 3 * time.Second}
	transport := &http.Transport{TLSHandshakeTimeout: 3 * time.Second, ResponseHeaderTimeout: 3 * time.Second, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if ip.IP.IsUnspecified() || ip.IP.IsMulticast() || ip.IP.IsLinkLocalUnicast() || ip.IP.IsLinkLocalMulticast() {
				continue
			}
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
			if err == nil {
				return conn, nil
			}
		}
		return nil, errors.New("webhook destination unavailable")
	}}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(data))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-PSP-Simulator-Event-ID", eventID)
	response, err := client.Do(request)
	if err != nil {
		return errors.New("webhook request failed")
	}
	defer response.Body.Close()
	if _, err := io.Copy(io.Discard, io.LimitReader(response.Body, 64*1024)); err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", response.StatusCode)
	}
	return nil
}
