package notion_test

import (
	"testing"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/notion"
)

func TestVerifySignature(t *testing.T) {
	t.Parallel()

	const secret = "secret_abc"
	body := []byte(`{"id":"evt","type":"comment.created"}`)
	valid := notion.Sign(secret, body)

	tests := []struct {
		name   string
		secret string
		body   []byte
		header string
		want   bool
	}{
		{name: "valid", secret: secret, body: body, header: valid, want: true},
		{name: "body changed", secret: secret, body: []byte(`{"id":"evt2"}`), header: valid, want: false},
		{name: "wrong secret", secret: "secret_other", body: body, header: valid, want: false},
		{name: "empty secret", secret: "", body: body, header: notion.Sign("", body), want: false},
		{name: "missing header", secret: secret, body: body, header: "", want: false},
		{name: "no prefix", secret: secret, body: body, header: valid[len("sha256="):], want: false},
		{name: "not hex", secret: secret, body: body, header: "sha256=zz", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := notion.VerifySignature(tt.secret, tt.body, tt.header); got != tt.want {
				t.Errorf("VerifySignature() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The expected value was computed independently:
// printf '%s' '{"a":1}' | openssl dgst -sha256 -hmac key
func TestSignKnownVector(t *testing.T) {
	t.Parallel()

	got := notion.Sign("key", []byte(`{"a":1}`))
	const want = "sha256=88a67f24bbcdaed0e6c997404bb79a743baf44c6bab2f4c27328e3009d22e342"
	if got != want {
		t.Errorf("Sign() = %q, want %q", got, want)
	}
}
