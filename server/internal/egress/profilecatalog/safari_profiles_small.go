package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var safari1561 = ClientProfile{
	clientHelloID: tls.HelloSafari_15_6_1,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize4MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}

var safari160 = ClientProfile{
	clientHelloID: tls.HelloSafari_16_0,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize4MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}

var safariIPad156 = ClientProfile{
	clientHelloID: tls.HelloIPad_15_6,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}

var safariIOS160 = ClientProfile{
	clientHelloID: tls.HelloIOS_16_0,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}

var safariIOS155 = ClientProfile{
	clientHelloID: tls.HelloIOS_15_5,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}

var safariIOS156 = ClientProfile{
	clientHelloID: tls.HelloIOS_15_6,
	settings: map[http2.SettingID]uint32{
		http2.SettingInitialWindowSize:    initialWindowSize2MiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams100,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingInitialWindowSize,
		http2.SettingMaxConcurrentStreams,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderScheme,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
	},
	connectionFlow: connectionFlow10485760,
}
