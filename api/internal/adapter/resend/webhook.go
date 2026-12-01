package resend

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

// ParseEvent decodes the JSON body into an Event.
func ParseEvent(body []byte) (provider.Event, error) {
	var e provider.Event
	if err := json.Unmarshal(body, &e); err != nil {
		return provider.Event{}, fmt.Errorf("decoding webhook payload: %w", err)
	}
	if e.Type == "" {
		return provider.Event{}, errors.New("webhook payload missing type")
	}
	return e, nil
}

// ErrBadSignature is returned when svix signature verification fails.
var ErrBadSignature = errors.New("resend webhook: signature verification failed")

// VerifyWebhook verifies a svix-signed Resend webhook. secret is the endpoint
// secret ("whsec_<base64>"). The signed content is "id.timestamp.body" and the
// svix-signature header is a space-separated list of "v1,<base64sig>" entries;
// verification succeeds if any entry matches. An empty secret is a caller error
// (dev mode is handled at the HTTP layer).
func VerifyWebhook(secret, svixID, svixTimestamp, svixSignature string, body []byte) error {
	if secret == "" {
		return errors.New("resend webhook: empty secret")
	}
	if svixID == "" || svixTimestamp == "" || svixSignature == "" {
		return fmt.Errorf("%w: missing svix headers", ErrBadSignature)
	}

	key := secret
	if trimmed, ok := strings.CutPrefix(key, "whsec_"); ok {
		key = trimmed
	}
	rawKey, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return fmt.Errorf("resend webhook: decoding secret: %w", err)
	}

	mac := hmac.New(sha256.New, rawKey)
	mac.Write([]byte(svixID + "." + svixTimestamp + "."))
	mac.Write(body)
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	for _, part := range strings.Split(svixSignature, " ") {
		_, sig, ok := strings.Cut(part, ",")
		if !ok {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(sig), []byte(expected)) == 1 {
			return nil
		}
	}
	return ErrBadSignature
}
