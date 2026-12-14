package catalog

import (
	tls "github.com/bogdanfinn/utls"
	"github.com/bogdanfinn/utls/dicttls"
	"golang.org/x/net/http2"
)

func cipherNames() map[uint16]string {
	return map[uint16]string{
		tls.GREASE_PLACEHOLDER:                               "GREASE_PLACEHOLDER",
		tls.TLS_AES_128_GCM_SHA256:                           "TLS_AES_128_GCM_SHA256",
		tls.TLS_AES_256_GCM_SHA384:                           "TLS_AES_256_GCM_SHA384",
		tls.TLS_CHACHA20_POLY1305_SHA256:                     "TLS_CHACHA20_POLY1305_SHA256",
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256:          "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256",
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:            "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384:          "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384",
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384:            "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
		tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256:    "TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256",
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256:      "TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256",
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA:               "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA",
		tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA:               "TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA",
		tls.TLS_RSA_WITH_AES_128_GCM_SHA256:                  "TLS_RSA_WITH_AES_128_GCM_SHA256",
		tls.TLS_RSA_WITH_AES_256_GCM_SHA384:                  "TLS_RSA_WITH_AES_256_GCM_SHA384",
		tls.TLS_RSA_WITH_AES_128_CBC_SHA:                     "TLS_RSA_WITH_AES_128_CBC_SHA",
		tls.TLS_RSA_WITH_AES_256_CBC_SHA:                     "TLS_RSA_WITH_AES_256_CBC_SHA",
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA:             "TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA",
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA:             "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA",
		tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA:                    "TLS_RSA_WITH_3DES_EDE_CBC_SHA",
		tls.TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA:              "TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA",
		tls.TLS_ECDHE_ECDSA_WITH_3DES_EDE_CBC_SHA:            "TLS_ECDHE_ECDSA_WITH_3DES_EDE_CBC_SHA",
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256:            "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256",
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256:          "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256",
		tls.DISABLED_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA384:   "DISABLED_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA384",
		tls.DISABLED_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA384: "DISABLED_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA384",
	}
}

func curveNames() map[uint16]string {
	return map[uint16]string{
		uint16(tls.GREASE_PLACEHOLDER):    "GREASE_PLACEHOLDER",
		uint16(tls.X25519):                "X25519",
		uint16(tls.X25519MLKEM768):        "X25519MLKEM768",
		uint16(tls.CurveP256):             "CurveP256",
		uint16(tls.CurveP384):             "CurveP384",
		uint16(tls.CurveP521):             "CurveP521",
		uint16(tls.X25519Kyber768Draft00): "X25519Kyber768Draft00",
		uint16(tls.FAKEFFDHE2048):         "FAKEFFDHE2048",
		uint16(tls.FAKEFFDHE3072):         "FAKEFFDHE3072",
	}
}

func signatureSchemeNames() map[uint16]string {
	return map[uint16]string{
		uint16(tls.GREASE_PLACEHOLDER):                     "GREASE_PLACEHOLDER",
		uint16(tls.ECDSAWithP256AndSHA256):                 "ECDSAWithP256AndSHA256",
		uint16(tls.PSSWithSHA256):                          "PSSWithSHA256",
		uint16(tls.PKCS1WithSHA256):                        "PKCS1WithSHA256",
		uint16(tls.ECDSAWithP384AndSHA384):                 "ECDSAWithP384AndSHA384",
		uint16(tls.PSSWithSHA384):                          "PSSWithSHA384",
		uint16(tls.PKCS1WithSHA384):                        "PKCS1WithSHA384",
		uint16(tls.PSSWithSHA512):                          "PSSWithSHA512",
		uint16(tls.PKCS1WithSHA512):                        "PKCS1WithSHA512",
		uint16(tls.PKCS1WithSHA1):                          "PKCS1WithSHA1",
		uint16(tls.ECDSAWithSHA1):                          "ECDSAWithSHA1",
		uint16(tls.ECDSAWithP521AndSHA512):                 "ECDSAWithP521AndSHA512",
		uint16(tls.FAKE_TLS_EMPTY_RENEGOTIATION_INFO_SCSV): "FAKE_TLS_EMPTY_RENEGOTIATION_INFO_SCSV",
	}
}

func versionNames() map[uint16]string {
	return map[uint16]string{
		tls.GREASE_PLACEHOLDER: "GREASE_PLACEHOLDER",
		tls.VersionTLS10:       "VersionTLS10",
		tls.VersionTLS11:       "VersionTLS11",
		tls.VersionTLS12:       "VersionTLS12",
		tls.VersionTLS13:       "VersionTLS13",
	}
}

func pointNames() map[uint8]string {
	return map[uint8]string{
		tls.PointFormatUncompressed: "PointFormatUncompressed",
	}
}

func compressionNames() map[uint8]string {
	return map[uint8]string{
		tls.CompressionNone: "CompressionNone",
	}
}

func certCompressionNames() map[uint16]string {
	return map[uint16]string{
		uint16(tls.CertCompressionBrotli): "CertCompressionBrotli",
		uint16(tls.CertCompressionZlib):   "CertCompressionZlib",
		uint16(tls.CertCompressionZstd):   "CertCompressionZstd",
	}
}

func pskModeNames() map[uint8]string {
	return map[uint8]string{
		tls.PskModeDHE: "PskModeDHE",
	}
}

func renegNames() map[tls.RenegotiationSupport]string {
	return map[tls.RenegotiationSupport]string{
		tls.RenegotiateOnceAsClient: "RenegotiateOnceAsClient",
		tls.RenegotiateNever:        "RenegotiateNever",
	}
}

func hkdfNames() map[uint16]string {
	return map[uint16]string{
		dicttls.HKDF_SHA256: "HKDF_SHA256",
	}
}

func aeadNames() map[uint16]string {
	return map[uint16]string{
		dicttls.AEAD_AES_128_GCM:       "AEAD_AES_128_GCM",
		dicttls.AEAD_AES_256_GCM:       "AEAD_AES_256_GCM",
		dicttls.AEAD_CHACHA20_POLY1305: "AEAD_CHACHA20_POLY1305",
	}
}

func settingIDNames() map[http2.SettingID]string {
	return map[http2.SettingID]string{
		http2.SettingHeaderTableSize:      "SettingHeaderTableSize",
		http2.SettingEnablePush:           "SettingEnablePush",
		http2.SettingMaxConcurrentStreams: "SettingMaxConcurrentStreams",
		http2.SettingInitialWindowSize:    "SettingInitialWindowSize",
		http2.SettingMaxFrameSize:         "SettingMaxFrameSize",
		http2.SettingMaxHeaderListSize:    "SettingMaxHeaderListSize",
		http2.SettingNoRFC7540Priorities:  "SettingNoRFC7540Priorities",
	}
}

func nameFor[V comparable](m map[V]string, v V) string {
	return m[v]
}
