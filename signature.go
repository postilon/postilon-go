package postilon

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"time"
)

// DefaultSignatureTolerance is how old (or how far in the future) a webhook signature's
// timestamp may be by default.
const DefaultSignatureTolerance = 5 * time.Minute

// VerifyOption changes how VerifyWebhookSignature checks a signature.
type VerifyOption func(*verifyConfig)

type verifyConfig struct {
	tolerance time.Duration
}

// WithTolerance accepts timestamps up to d away from now, instead of DefaultSignatureTolerance.
func WithTolerance(d time.Duration) VerifyOption {
	return func(c *verifyConfig) { c.tolerance = d }
}

// VerifyWebhookSignature checks the X-Postilon-Signature header of a webhook request:
// t=<unix>,v1=<hex>, where v1 is the HMAC-SHA256 of "<t>.<raw body>" keyed with the endpoint's
// signing secret. Pass the body exactly as received, before any JSON parsing. It returns false
// for a missing or malformed header, a wrong signature or a timestamp outside the tolerance.
func VerifyWebhookSignature(rawBody []byte, header, secret string, opts ...VerifyOption) bool {
	c := verifyConfig{tolerance: DefaultSignatureTolerance}
	for _, opt := range opts {
		opt(&c)
	}
	if header == "" || secret == "" {
		return false
	}

	var timestamp string
	var signatures [][]byte
	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch key {
		case "t":
			timestamp = value
		case "v1":
			if sig, err := hex.DecodeString(value); err == nil && len(sig) == sha256.Size {
				signatures = append(signatures, sig)
			}
		}
	}
	if !isDigits(timestamp) || len(signatures) == 0 {
		return false
	}
	t, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	age := float64(time.Now().UnixNano())/1e9 - float64(t)
	if math.Abs(age) > c.tolerance.Seconds() {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(rawBody)
	expected := mac.Sum(nil)
	for _, sig := range signatures {
		if hmac.Equal(sig, expected) {
			return true
		}
	}
	return false
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
