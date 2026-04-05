package hasher

import (
	"crypto/sha256"
	"fmt"
)

// HashContent returns the SHA-256 hex digest of the given content.
func HashContent(content string) string {
	h := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%x", h)
}
