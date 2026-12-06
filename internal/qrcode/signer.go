package qrcode

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// Signer signs local test payloads. It never holds real participant credentials.
type Signer struct {
	key    *ecdsa.PrivateKey
	header string
	jwks   []byte
}

// NewTestSigner creates an ephemeral ES256 key and a self-signed test certificate.
func NewTestSigner(baseURL string) (*Signer, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate test QR key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	template := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "PSP Simulator LOCAL TEST ONLY"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("generate test QR certificate: %w", err)
	}
	fingerprint := sha256.Sum256(der)
	kid := base64.RawURLEncoding.EncodeToString(fingerprint[:])
	header, err := json.Marshal(map[string]string{"alg": "ES256", "kid": kid, "x5t#S256": kid, "jku": baseURL + "/qr-jwks"})
	if err != nil {
		return nil, err
	}
	jwks, err := json.Marshal(map[string]any{"keys": []any{map[string]any{"kty": "EC", "crv": "P-256", "alg": "ES256", "use": "sig", "key_ops": []string{"verify"}, "kid": kid, "x5t#S256": kid, "x": base64.RawURLEncoding.EncodeToString(key.X.FillBytes(make([]byte, 32))), "y": base64.RawURLEncoding.EncodeToString(key.Y.FillBytes(make([]byte, 32))), "x5c": []string{base64.StdEncoding.EncodeToString(der)}}}})
	if err != nil {
		return nil, err
	}
	return &Signer{key: key, header: base64.RawURLEncoding.EncodeToString(header), jwks: jwks}, nil
}

// JWKS returns a copy of the public verification keys.
func (s *Signer) JWKS() []byte { return append([]byte(nil), s.jwks...) }

// Sign returns a compact JWS with a JOSE-format ES256 signature.
func (s *Signer) Sign(payload []byte) (string, error) {
	input := s.header + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(input))
	r, v, err := ecdsa.Sign(rand.Reader, s.key, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign QR payload: %w", err)
	}
	signature := append(r.FillBytes(make([]byte, 32)), v.FillBytes(make([]byte, 32))...)
	return input + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}
