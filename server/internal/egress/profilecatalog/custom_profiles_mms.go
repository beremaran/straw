package profilecatalog

import (
	"math"

	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var mmsIOS2 = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:  clientMMSIOS,
		Version: "2",
		Seed:    nil,
		SpecFactory: func() (tls.ClientHelloSpec, error) {
			return tls.ClientHelloSpec{
				CipherSuites: []uint16{
					0x1301,
					0x1302,
					0x1303,
					0xc02b,
					0xc02f,
					0xc02c,
					0xc030,
					0xcca9,
					0xcca8,
					0xc009,
					0xc013,
					0xc00a,
					0xc014,
					0x009c,
					0x009d,
					0x002f,
					0x0035,
					0x000a,
				},
				CompressionMethods: []uint8{
					tls.CompressionNone,
				},
				Extensions: []tls.TLSExtension{
					&tls.SNIExtension{},
					&tls.ExtendedMasterSecretExtension{},
					&tls.RenegotiationInfoExtension{Renegotiation: tls.RenegotiateOnceAsClient},
					&tls.SupportedCurvesExtension{Curves: []tls.CurveID{
						tls.CurveID(tls.X25519),
						tls.CurveID(tls.CurveP256),
						tls.CurveID(tls.CurveP384),
					}},
					&tls.SupportedPointsExtension{SupportedPoints: []uint8{
						tls.PointFormatUncompressed,
					}},
					&tls.SessionTicketExtension{},
					&tls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: []tls.SignatureScheme{
						0x0403,
						0x0804,
						0x0401,
						0x0503,
						0x0805,
						0x0501,
						0x0806,
						0x0601,
						0x0201,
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
				},
			}, nil
		},
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize4KiB,
		http2.SettingEnablePush:           1,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxFrameSize:         maxFrameSize16KiB,
		http2.SettingMaxHeaderListSize:    math.MaxUint32,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxFrameSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow15663105,
}

var mmsIOS = ClientProfile{
	clientHelloID: tls.ClientHelloID{
		Client:  clientMMSIOS,
		Version: "1",
		Seed:    nil,
		SpecFactory: func() (tls.ClientHelloSpec, error) {
			return tls.ClientHelloSpec{
				CipherSuites: []uint16{
					0x1303,
					0x1301,
					0x1302,
					0xcca9,
					0xcca8,
					0xc02b,
					0xc02f,
					0xc02c,
					0xc030,
					0xc009,
					0xc013,
					0xc00a,
					0xc014,
					0x009c,
					0x009d,
					0x002f,
					0x0035,
					0x000a,
				},
				CompressionMethods: []uint8{
					tls.CompressionNone,
				},
				Extensions: []tls.TLSExtension{
					&tls.SNIExtension{},
					&tls.ExtendedMasterSecretExtension{},
					&tls.RenegotiationInfoExtension{Renegotiation: tls.RenegotiateOnceAsClient},
					&tls.SupportedCurvesExtension{Curves: []tls.CurveID{
						tls.CurveID(tls.X25519),
						tls.CurveID(tls.CurveP256),
						tls.CurveID(tls.CurveP384),
					}},
					&tls.SupportedPointsExtension{SupportedPoints: []uint8{
						tls.PointFormatUncompressed,
					}},
					&tls.SessionTicketExtension{},
					&tls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: []tls.SignatureScheme{
						0x0403,
						0x0804,
						0x0401,
						0x0503,
						0x0805,
						0x0501,
						0x0806,
						0x0601,
						0x0201,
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
				},
			}, nil
		},
	},
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize4KiB,
		http2.SettingEnablePush:           1,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxFrameSize:         maxFrameSize16KiB,
		http2.SettingMaxHeaderListSize:    math.MaxUint32,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxFrameSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow15663105,
}
