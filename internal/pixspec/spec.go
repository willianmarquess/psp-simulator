package pixspec

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

const (
	Version = "2.10.0"
	SHA256  = "5c39d711674551c2ce2ced9263724d58237ea84cf9594950a5c479a96e354310"
)

func Load(path string) ([]byte, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read Pix OpenAPI document: %w", err)
	}
	digest := sha256.Sum256(contents)
	actual := hex.EncodeToString(digest[:])
	if actual != SHA256 {
		return nil, fmt.Errorf("verify Pix OpenAPI document: SHA-256 %s, want %s", actual, SHA256)
	}
	return contents, nil
}
