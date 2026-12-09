package receipt

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

func (s *Service) expired(r Record) bool { return !s.cfg.Now().Before(r.ExpiresAt) }
func (s *Service) signature(id string, values url.Values) string {
	h := hmac.New(sha256.New, s.cfg.SigningKey)
	_, _ = io.WriteString(h, id+"\n"+values.Encode())

	return hex.EncodeToString(h.Sum(nil))
}

func validSHA256(value string) bool {
	if len(value) != sha256HexBytes {
		return false
	}

	_, err := hex.DecodeString(value)

	return err == nil
}

func validID(value string) bool {
	if len(value) != len(receiptIDPrefix)+(receiptIDRandomBytes*hexCharsPerByte) || !strings.HasPrefix(value, receiptIDPrefix) {
		return false
	}

	_, err := hex.DecodeString(strings.TrimPrefix(value, receiptIDPrefix))

	return err == nil
}

func newID() (string, error) {
	var raw [receiptIDRandomBytes]byte

	_, err := rand.Read(raw[:])
	if err != nil {
		return "", fmt.Errorf("generate receipt id: %w", err)
	}

	return receiptIDPrefix + hex.EncodeToString(raw[:]), nil
}

func deploymentPrefix(deploymentID string) string {
	return "deployments/" + url.PathEscape(deploymentID) + "/receipts/"
}

func recordKey(deploymentID, id string) string {
	return deploymentPrefix(deploymentID) + id + "/record.json"
}
func bodyKey(deploymentID, id string) string { return deploymentPrefix(deploymentID) + id + "/body" }
func partKey(deploymentID, id string, number int) string {
	return deploymentPrefix(deploymentID) + id + "/parts/" + strconv.Itoa(number)
}

func partKeys(deploymentID, id string, parts []Part) []string {
	keys := make([]string, len(parts))
	for i, p := range parts {
		keys[i] = partKey(deploymentID, id, p.Number)
	}

	return keys
}

func idempotencyKey(deploymentID, key string) string {
	sum := sha256.Sum256([]byte(key))

	return "deployments/" + url.PathEscape(deploymentID) + "/idempotency/" + hex.EncodeToString(sum[:])
}

func deploymentFromRecordKey(key string) string {
	parts := strings.Split(key, "/")
	if len(parts) < 5 || parts[0] != "deployments" || parts[2] != "receipts" {
		return ""
	}

	value, err := url.PathUnescape(parts[1])
	if err != nil {
		return ""
	}

	return value
}
