// Package notion is a minimal client for the parts of the Notion API the
// bridge needs: webhook events, their signatures and comments.
package notion

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// SignatureHeader carries the HMAC of the webhook request body.
const SignatureHeader = "X-Notion-Signature"

const signaturePrefix = "sha256="

// Sign returns the X-Notion-Signature value for body: "sha256=" followed by
// the hex HMAC-SHA256 of body keyed with secret (the subscription's
// verification token).
func Sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature reports whether header is the signature of body under secret.
// The comparison takes constant time, so a caller cannot guess the signature
// byte by byte from response timings. An empty secret never verifies.
func VerifySignature(secret string, body []byte, header string) bool {
	if secret == "" {
		return false
	}
	hexSum, ok := strings.CutPrefix(header, signaturePrefix)
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSum)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}
