package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var okhttp4Android13 = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:      "OkHttp4Android13",
		Version:     okhttpVersion410,
		Seed:        nil,
		SpecFactory: okhttp4Android10.GetClientHelloSpec,
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize: initialWindowSize16MiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
	},
	headerPriority: &http2.PriorityParam{},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow16711681,
}

var okhttp4Android12 = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:      "OkHttp4Android12",
		Version:     okhttpVersion410,
		Seed:        nil,
		SpecFactory: okhttp4Android10.GetClientHelloSpec,
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize: initialWindowSize16MiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
	},
	headerPriority: &http2.PriorityParam{},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow16711681,
}

var okhttp4Android11 = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:      "OkHttp4Android11",
		Version:     okhttpVersion410,
		Seed:        nil,
		SpecFactory: okhttp4Android10.GetClientHelloSpec,
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize: initialWindowSize16MiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
	},
	headerPriority: &http2.PriorityParam{},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow16711681,
}

var okhttp4Android10 = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:  "OkHttp4Android10",
		Version: okhttpVersion410,
		Seed:    nil,
		SpecFactory: func() (tls.ClientHelloSpec, error) {
			return tls.ClientHelloSpec{
				CipherSuites: []uint16{
					tls.TLS_AES_128_GCM_SHA256,
					tls.TLS_AES_256_GCM_SHA384,
					tls.TLS_CHACHA20_POLY1305_SHA256,
					tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
					tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
					tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
					tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
					tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
					tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
					tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
					tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
					tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
					tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
					tls.TLS_RSA_WITH_AES_128_CBC_SHA,
					tls.TLS_RSA_WITH_AES_256_CBC_SHA,
				},
				CompressionMethods: []byte{
					tls.CompressionNone,
				},
				Extensions: []tls.TLSExtension{
					&tls.SNIExtension{},
					&tls.ExtendedMasterSecretExtension{},
					&tls.RenegotiationInfoExtension{Renegotiation: tls.RenegotiateNever},
					&tls.SupportedCurvesExtension{Curves: []tls.CurveID{
						tls.X25519,
						tls.CurveP256,
						tls.CurveP384,
					}},
					&tls.SupportedPointsExtension{SupportedPoints: []byte{
						tls.PointFormatUncompressed,
					}},
					&tls.SessionTicketExtension{},
					&tls.ALPNExtension{AlpnProtocols: []string{"h2", alpnHTTP11}},
					&tls.StatusRequestExtension{},
					&tls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: []tls.SignatureScheme{
						tls.ECDSAWithP256AndSHA256,
						tls.PSSWithSHA256,
						tls.PKCS1WithSHA256,
						tls.ECDSAWithP384AndSHA384,
						tls.PSSWithSHA384,
						tls.PKCS1WithSHA384,
						tls.PSSWithSHA512,
						tls.PKCS1WithSHA512,
						tls.PKCS1WithSHA1,
					}},
					&tls.KeyShareExtension{KeyShares: []tls.KeyShare{
						{Group: tls.X25519},
					}},
					&tls.PSKKeyExchangeModesExtension{Modes: []uint8{
						tls.PskModeDHE,
					}},
					&tls.SupportedVersionsExtension{Versions: []uint16{
						tls.VersionTLS13,
						tls.VersionTLS12,
					}},
					&tls.UtlsPaddingExtension{GetPaddingLen: tls.BoringPaddingStyle},
				},
			}, nil
		},
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize: initialWindowSize16MiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
	},
	headerPriority: &http2.PriorityParam{},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow16711681,
}
