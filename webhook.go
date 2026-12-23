package nexmail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrWebhookSignature means the delivery was not signed by nexmail with this secret, or is too old.
var ErrWebhookSignature = errors.New("nexmail: invalid webhook signature")

// WebhookTolerance is how old a delivery may be.
const WebhookTolerance = 5 * time.Minute

// VerifyWebhook checks a webhook's signature and returns the event. rawBody is the body exactly as
// it arrived, signature is the NexMail-Signature header, and secret is the endpoint's signing
// secret (whsec_...).
func VerifyWebhook(rawBody []byte, signature, secret string) (*WebhookEventEnvelope, error) {
	stamp, given, ok := strings.Cut(strings.TrimPrefix(signature, "t="), ",v1=")
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if !ok || err != nil || secret == "" {
		return nil, ErrWebhookSignature
	}
	sum, err := hex.DecodeString(given)
	if err != nil {
		return nil, ErrWebhookSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stamp + "."))
	mac.Write(rawBody)
	age := time.Since(time.Unix(seconds, 0))
	if !hmac.Equal(mac.Sum(nil), sum) || age > WebhookTolerance || age < -WebhookTolerance {
		return nil, ErrWebhookSignature
	}
	event := new(WebhookEventEnvelope)
	if err := json.Unmarshal(rawBody, event); err != nil {
		return nil, err
	}
	return event, nil
}
