package catalog

import (
	"fmt"
	"strconv"
	"strings"
)

func renderExtension(e Extension) string {
	switch e.Type {
	case "key_share":
		var shares []string
		for _, ks := range e.KeyShares {
			s := "{Group: " + emitTyped("tls", "tls.CurveID", ks.Group)
			if len(ks.Data) > 0 {
				s += ", Data: " + emitBytes(ks.Data)
			}
			s += "}"
			shares = append(shares, s)
		}
		return fmt.Sprintf("&tls.KeyShareExtension{KeyShares: []tls.KeyShare{%s}}", strings.Join(shares, ", "))

	case "sni":
		if e.ServerName == "" {
			return "&tls.SNIExtension{}"
		}
		return fmt.Sprintf("&tls.SNIExtension{ServerName: %s}", goString(e.ServerName))

	case "alpn":
		return fmt.Sprintf("&tls.ALPNExtension{AlpnProtocols: %s}", emitStringList(e.ALPN))

	case "application_settings":
		return fmt.Sprintf("&tls.ApplicationSettingsExtension{SupportedProtocols: %s}", emitStringList(e.SupportedProtocols))

	case "application_settings_new":
		return fmt.Sprintf("&tls.ApplicationSettingsExtensionNew{SupportedProtocols: %s}", emitStringList(e.SupportedProtocols))

	case "supported_curves":
		return fmt.Sprintf("&tls.SupportedCurvesExtension{Curves: %s}", emitTypedList("[]tls.CurveID", "tls", "tls.CurveID", e.Curves))

	case "supported_points":
		return fmt.Sprintf("&tls.SupportedPointsExtension{SupportedPoints: %s}", emitTypedList("[]uint8", "tls", "", e.Points))

	case "signature_algorithms":
		return fmt.Sprintf("&tls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: %s}", emitTypedList("[]tls.SignatureScheme", "tls", "tls.SignatureScheme", e.SignatureSchemes))

	case "supported_versions":
		return fmt.Sprintf("&tls.SupportedVersionsExtension{Versions: %s}", emitUint16List(e.Versions))

	case "psk_key_exchange_modes":
		return fmt.Sprintf("&tls.PSKKeyExchangeModesExtension{Modes: %s}", emitTypedList("[]uint8", "tls", "", e.PSKModes))

	case "compress_certificate":
		return fmt.Sprintf("&tls.UtlsCompressCertExtension{Algorithms: %s}", emitTypedList("[]tls.CertCompressionAlgo", "tls", "tls.CertCompressionAlgo", e.CertCompression))

	case "session_ticket":
		return "&tls.SessionTicketExtension{}"

	case "pre_shared_key":
		if e.OmitEmptyPSK {
			return "&tls.UtlsPreSharedKeyExtension{OmitEmptyPsk: true}"
		}
		return "&tls.UtlsPreSharedKeyExtension{}"

	case "padding":
		if e.PaddingStyle == "boring" {
			return "&tls.UtlsPaddingExtension{GetPaddingLen: tls.BoringPaddingStyle}"
		}
		return "&tls.UtlsPaddingExtension{}"

	case "fake_record_size_limit":
		return fmt.Sprintf("&tls.FakeRecordSizeLimitExtension{Limit: %d}", e.FakeRecordSizeLimit)

	case "generic":
		return fmt.Sprintf("&tls.GenericExtension{Id: %d, Data: %s}", e.GenericID, emitBytes(e.GenericData))

	case "renegotiation_info":
		if e.Renegotiation != "" {
			return fmt.Sprintf("&tls.RenegotiationInfoExtension{Renegotiation: tls.%s}", e.Renegotiation)
		}
		return "&tls.RenegotiationInfoExtension{}"

	case "extended_master_secret":
		return "&tls.ExtendedMasterSecretExtension{}"

	case "status_request":
		return "&tls.StatusRequestExtension{}"

	case "signed_certificate_timestamp":
		return "&tls.SCTExtension{}"

	case "grease":
		return "&tls.UtlsGREASEExtension{}"

	case "delegated_credentials":
		return "&tls.DelegatedCredentialsExtension{}"

	case "encrypted_client_hello":
		if isBoringGREASEECH(e) {
			return "tls.BoringGREASEECH()"
		}
		var suites []string
		for _, cs := range e.ECHCipherSuites {
			suites = append(suites, fmt.Sprintf("{KdfId: %s, AeadId: %s}", emitTyped("dicttls", "", cs.KDF), emitTyped("dicttls", "", cs.AEAD)))
		}
		var lens []string
		for _, l := range e.ECHPayloadLens {
			lens = append(lens, strconv.Itoa(l))
		}
		return fmt.Sprintf("&tls.GREASEEncryptedClientHelloExtension{CandidateCipherSuites: []tls.HPKESymmetricCipherSuite{%s}, CandidatePayloadLens: []uint16{%s}}",
			strings.Join(suites, ", "), strings.Join(lens, ", "))

	default:
		return fmt.Sprintf("/* unsupported extension %q */ nil", e.Type)
	}
}

func isBoringGREASEECH(e Extension) bool {
	if len(e.ECHCipherSuites) != 1 || len(e.ECHPayloadLens) != 4 {
		return false
	}
	cs := e.ECHCipherSuites[0]
	if cs.KDF.Value != 1 || cs.AEAD.Value != 1 {
		return false
	}
	want := []int{128, 160, 192, 224}
	for i, l := range e.ECHPayloadLens {
		if l != want[i] {
			return false
		}
	}
	return true
}
