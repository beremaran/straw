package catalog

import (
	"fmt"
	"reflect"

	tls "github.com/bogdanfinn/utls"
)

func extractExtension(
	ext tls.TLSExtension,
	curveNames map[uint16]string,
	schemeNames map[uint16]string,
	versionNames map[uint16]string,
	pointNames map[uint8]string,
	certCompressionNames map[uint16]string,
	pskModeNames map[uint8]string,
	renegNames map[tls.RenegotiationSupport]string,
	hkdfNames map[uint16]string,
	aeadNames map[uint16]string,
) (Extension, error) {
	switch e := ext.(type) {
	case *tls.KeyShareExtension:
		shares := make([]KeyShare, 0, len(e.KeyShares))
		for _, ks := range e.KeyShares {
			shares = append(shares, KeyShare{Group: Typed{Value: int(ks.Group), Name: nameFor(curveNames, uint16(ks.Group))}, Data: append([]byte(nil), ks.Data...)})
		}
		return Extension{Type: "key_share", KeyShares: shares}, nil

	case *tls.SNIExtension:
		return Extension{Type: "sni", ServerName: e.ServerName}, nil

	case *tls.ALPNExtension:
		return Extension{Type: "alpn", ALPN: append([]string(nil), e.AlpnProtocols...)}, nil

	case *tls.ApplicationSettingsExtension:
		return Extension{Type: "application_settings", SupportedProtocols: append([]string(nil), e.SupportedProtocols...)}, nil

	case *tls.ApplicationSettingsExtensionNew:
		return Extension{Type: "application_settings_new", SupportedProtocols: append([]string(nil), e.SupportedProtocols...)}, nil

	case *tls.SupportedCurvesExtension:
		curves := make([]Typed, 0, len(e.Curves))
		for _, c := range e.Curves {
			curves = append(curves, Typed{Value: int(c), Name: nameFor(curveNames, uint16(c))})
		}
		return Extension{Type: "supported_curves", Curves: curves}, nil

	case *tls.SupportedPointsExtension:
		points := make([]Typed, 0, len(e.SupportedPoints))
		for _, p := range e.SupportedPoints {
			points = append(points, Typed{Value: int(p), Name: nameFor(pointNames, p)})
		}
		return Extension{Type: "supported_points", Points: points}, nil

	case *tls.SignatureAlgorithmsExtension:
		schemes := make([]Typed, 0, len(e.SupportedSignatureAlgorithms))
		for _, s := range e.SupportedSignatureAlgorithms {
			schemes = append(schemes, Typed{Value: int(s), Name: nameFor(schemeNames, uint16(s))})
		}
		return Extension{Type: "signature_algorithms", SignatureSchemes: schemes}, nil

	case *tls.SupportedVersionsExtension:
		versions := make([]Typed, 0, len(e.Versions))
		for _, v := range e.Versions {
			versions = append(versions, Typed{Value: int(v), Name: nameFor(versionNames, v)})
		}
		return Extension{Type: "supported_versions", Versions: versions}, nil

	case *tls.PSKKeyExchangeModesExtension:
		modes := make([]Typed, 0, len(e.Modes))
		for _, m := range e.Modes {
			modes = append(modes, Typed{Value: int(m), Name: nameFor(pskModeNames, m)})
		}
		return Extension{Type: "psk_key_exchange_modes", PSKModes: modes}, nil

	case *tls.UtlsCompressCertExtension:
		algos := make([]Typed, 0, len(e.Algorithms))
		for _, a := range e.Algorithms {
			algos = append(algos, Typed{Value: int(a), Name: nameFor(certCompressionNames, uint16(a))})
		}
		return Extension{Type: "compress_certificate", CertCompression: algos}, nil

	case *tls.SessionTicketExtension:
		return Extension{Type: "session_ticket"}, nil

	case *tls.UtlsPreSharedKeyExtension:
		return Extension{Type: "pre_shared_key", OmitEmptyPSK: pskOmitEmptyPsk(e)}, nil

	case *tls.UtlsPaddingExtension:
		style := ""
		switch e.GetPaddingLen {
		case nil:
		default:
			gotLen, gotPad := e.GetPaddingLen(0x100)
			wantLen, wantPad := tls.BoringPaddingStyle(0x100)
			if gotLen != wantLen || gotPad != wantPad {
				return Extension{}, fmt.Errorf("unknown padding style in profile (got %d, %t for input 0x100)", gotLen, gotPad)
			}
			style = "boring"
		}
		return Extension{Type: "padding", PaddingStyle: style}, nil

	case *tls.FakeRecordSizeLimitExtension:
		return Extension{Type: "fake_record_size_limit", FakeRecordSizeLimit: int(e.Limit)}, nil

	case *tls.GenericExtension:
		return Extension{Type: "generic", GenericID: int(e.Id), GenericData: append([]byte(nil), e.Data...)}, nil

	case *tls.RenegotiationInfoExtension:
		return Extension{Type: "renegotiation_info", Renegotiation: nameFor(renegNames, e.Renegotiation)}, nil

	case *tls.ExtendedMasterSecretExtension:
		return Extension{Type: "extended_master_secret"}, nil

	case *tls.StatusRequestExtension:
		return Extension{Type: "status_request"}, nil

	case *tls.SCTExtension:
		return Extension{Type: "signed_certificate_timestamp"}, nil

	case *tls.UtlsGREASEExtension:
		return Extension{Type: "grease"}, nil

	case *tls.DelegatedCredentialsExtension:
		return Extension{Type: "delegated_credentials"}, nil

	case *tls.GREASEEncryptedClientHelloExtension:
		suites := make([]ECHCipherSuite, 0, len(e.CandidateCipherSuites))
		for _, cs := range e.CandidateCipherSuites {
			suites = append(suites, ECHCipherSuite{
				KDF:  Typed{Value: int(cs.KdfId), Name: nameFor(hkdfNames, uint16(cs.KdfId))},
				AEAD: Typed{Value: int(cs.AeadId), Name: nameFor(aeadNames, uint16(cs.AeadId))},
			})
		}
		lens := make([]int, 0, len(e.CandidatePayloadLens))
		for _, l := range e.CandidatePayloadLens {
			lens = append(lens, int(l))
		}
		return Extension{Type: "encrypted_client_hello", ECHCipherSuites: suites, ECHPayloadLens: lens}, nil

	default:
		return Extension{}, fmt.Errorf("unsupported TLS extension type %T", ext)
	}
}

func pskOmitEmptyPsk(e *tls.UtlsPreSharedKeyExtension) bool {
	f := reflect.ValueOf(e).Elem().FieldByName("OmitEmptyPsk")
	return f.IsValid() && f.Bool()
}
