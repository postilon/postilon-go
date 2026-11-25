package postilon

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

const testSecret = "whsec_test_fixture_secret"

// sign signs like the server's crypto.SignWebhookPayload:
// t=<unix>,v1=hex(HMAC-SHA256(secret, "<t>.<body>")).
func sign(body, secret string, t int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%d.%s", t, body)
	return fmt.Sprintf("t=%d,v1=%s", t, hex.EncodeToString(mac.Sum(nil)))
}

func now() int64 { return time.Now().Unix() }

const testBody = `{"id":"evt_1","type":"email.delivered","data":{"email_id":"msg_1"}}`

var anyAge = WithTolerance(math.MaxInt64)

func TestVerifyServerSignatures(t *testing.T) {
	// Signed by the Postilon API server itself.
	vectors := []struct{ secret, payload, header string }{
		// crypto.SignWebhookPayload("whsec_test", `{"type":"email.delivered"}`, 1700000000)
		{"whsec_test", `{"type":"email.delivered"}`, "t=1700000000,v1=d4d4b7b21b35fef2e6cc16378126f64094d119127d0d71bd32b6d7ff75821fc8"},
		// The vector of the Node and Python SDKs, with non-ASCII text.
		{testSecret, `{"id":"evt_2bC5dE8fG1hJ4kL7mN0p","type":"email.delivered","data":{"subject":"Grüße – 🎉"}}`, "t=1761386403,v1=7aed1efef187a50bfc3f2cc7d81ec15fe66f294727a58336826aa6878d7b96f6"},
	}
	for _, v := range vectors {
		if !VerifyWebhookSignature([]byte(v.payload), v.header, v.secret, anyAge) {
			t.Errorf("rejected %s", v.header)
		}
		// Old timestamps are refused by default.
		if VerifyWebhookSignature([]byte(v.payload), v.header, v.secret) {
			t.Errorf("accepted %s with the default tolerance", v.header)
		}
	}
}

func TestVerifyFreshSignature(t *testing.T) {
	header := sign(testBody, testSecret, now())
	if !VerifyWebhookSignature([]byte(testBody), header, testSecret) {
		t.Error("rejected a fresh signature")
	}
	if !NewClient("ps_test_x").Webhooks.VerifySignature([]byte(testBody), header, testSecret) {
		t.Error("rejected a fresh signature through the client")
	}
}

func TestVerifyRejectsTamperingAndWrongSecret(t *testing.T) {
	header := sign(testBody, testSecret, now())
	for _, body := range []string{strings.Replace(testBody, "msg_1", "msg_2", 1), testBody + " "} {
		if VerifyWebhookSignature([]byte(body), header, testSecret) {
			t.Errorf("accepted tampered body %s", body)
		}
	}
	if VerifyWebhookSignature([]byte(testBody), sign(testBody, "whsec_other", now()), testSecret) {
		t.Error("accepted the wrong secret")
	}
	if VerifyWebhookSignature([]byte(testBody), header, "") {
		t.Error("accepted an empty secret")
	}
}

func TestVerifyTolerance(t *testing.T) {
	n := now()
	tests := []struct {
		t    int64
		opts []VerifyOption
		want bool
	}{
		{n - 301, nil, false},
		{n + 301, nil, false},
		{n - 290, nil, true},
		{n + 290, nil, true},
		{n - 290, []VerifyOption{WithTolerance(time.Minute)}, false},
		{n - 3000, []VerifyOption{WithTolerance(time.Hour)}, true},
	}
	for _, tt := range tests {
		got := VerifyWebhookSignature([]byte(testBody), sign(testBody, testSecret, tt.t), testSecret, tt.opts...)
		if got != tt.want {
			t.Errorf("timestamp now%+d: got %v, want %v", tt.t-n, got, tt.want)
		}
	}
}

func TestVerifyMalformedHeaders(t *testing.T) {
	good := sign(testBody, testSecret, now())
	ts := good[2:strings.Index(good, ",")]
	v1 := good[strings.Index(good, "v1=")+3:]
	for _, header := range []string{
		"",
		"garbage",
		"t=" + ts,
		"v1=" + v1,
		"t=,v1=" + v1,
		"t=abc,v1=" + v1,
		"t=-" + ts + ",v1=" + v1,
		"t=+" + ts + ",v1=" + v1,
		"t=99999999999999999999999,v1=" + v1, // overflows int64
		"t=" + ts + ",v1=abcd",               // too short
		"t=" + ts + ",v1=" + v1 + "00",       // too long
		"t=" + ts + ",v1=" + strings.Repeat("z", 64), // not hex
		"t=" + ts + ",v0=" + v1,
	} {
		if VerifyWebhookSignature([]byte(testBody), header, testSecret) {
			t.Errorf("accepted %q", header)
		}
	}
}

func TestVerifySpacesAndSeveralSignatures(t *testing.T) {
	tPart, v1Part, _ := strings.Cut(sign(testBody, testSecret, now()), ",")
	if !VerifyWebhookSignature([]byte(testBody), " "+tPart+" , "+v1Part+" ", testSecret) {
		t.Error("rejected a header with spaces")
	}
	if !VerifyWebhookSignature([]byte(testBody), tPart+",v1="+strings.Repeat("0", 64)+","+v1Part, testSecret) {
		t.Error("rejected a header whose second v1 matches")
	}
	if !VerifyWebhookSignature([]byte(testBody), "v1="+strings.ToUpper(v1Part[3:])+","+tPart, testSecret) {
		t.Error("rejected an upper-case signature before the timestamp")
	}
}
