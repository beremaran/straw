package wiretest

import (
	"crypto/tls"
	"fmt"
)

func normalizeCipherSuite(id uint16) string {
	if isGREASE(id) {
		return profileGoldenGREASE
	}

	return tls.CipherSuiteName(id)
}

func normalizeTLSExtension(id uint16) string {
	if isGREASE(id) {
		return profileGoldenGREASE
	}

	if name, ok := tlsExtensionNames[id]; ok {
		return name
	}

	return fmt.Sprintf("extension_%d", id)
}

func normalizeTLSVersion(version uint16) string {
	if isGREASE(version) {
		return profileGoldenGREASE
	}

	switch version {
	case tls.VersionTLS13:
		return "TLS1.3"
	case tls.VersionTLS12:
		return "TLS1.2"
	default:
		return fmt.Sprintf("TLS_%04x", version)
	}
}

var curveNames = map[tls.CurveID]string{
	tls.X25519:    "X25519",
	tls.CurveP256: "P-256",
	tls.CurveP384: "P-384",
}

func normalizeCurve(curve uint16) string {
	if isGREASE(curve) {
		return profileGoldenGREASE
	}

	if name, ok := curveNames[tls.CurveID(curve)]; ok {
		return name
	}

	return fmt.Sprintf("curve_%d", curve)
}

func normalizeSignature(signature uint16) string {
	if name, ok := signatureNames[tls.SignatureScheme(signature)]; ok {
		return name
	}

	return fmt.Sprintf("signature_%d", signature)
}

func isGREASE(value uint16) bool {
	return value&0x0f0f == 0x0a0a && value>>8 == value&0xff
}
