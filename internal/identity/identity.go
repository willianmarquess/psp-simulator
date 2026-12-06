// Package identity carries authenticated simulator clients and their receivers.
package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"slices"
)

// Client is a local simulator credential, not an OAuth access token issuer.
type Client struct {
	Receiver string   `json:"receiver"`
	Token    string   `json:"token"`
	Keys     []string `json:"keys"`
	Scopes   []string `json:"scopes"`
}

type contextKey struct{}

// Authenticate checks a configured bearer credential in constant time.
func Authenticate(clients []Client, token string) (Client, bool) {
	for _, client := range clients {
		if token != "" && subtle.ConstantTimeCompare([]byte(client.Token), []byte(token)) == 1 {
			return client, true
		}
	}
	return Client{}, false
}

// WithClient attaches the authenticated principal to a request context.
func WithClient(ctx context.Context, client Client) context.Context {
	client.Keys = slices.Clone(client.Keys)
	client.Scopes = slices.Clone(client.Scopes)
	return context.WithValue(ctx, contextKey{}, client)
}

// FromContext reads the authenticated principal.
func FromContext(ctx context.Context) (Client, bool) {
	client, ok := ctx.Value(contextKey{}).(Client)
	return client, ok && client.Receiver != ""
}

// Receiver returns the authenticated receiver or fails closed.
func Receiver(ctx context.Context) (string, error) {
	client, ok := FromContext(ctx)
	if !ok {
		return "", errors.New("missing receiver identity")
	}
	return client.Receiver, nil
}

// Allows reports whether the client has the requested scope.
func (c Client) Allows(scope string) bool { return slices.Contains(c.Scopes, scope) }

// Owns reports whether a Pix key belongs to the configured receiver.
func (c Client) Owns(key string) bool { return slices.Contains(c.Keys, key) }
