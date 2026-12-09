package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var chrome112 = ClientProfile{
	clientHelloID: tls.HelloChrome_112,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}

var chrome116PSK = ClientProfile{
	clientHelloID: tls.HelloChrome_112_PSK,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}

var chrome116PSKPQ = ClientProfile{
	clientHelloID: tls.HelloChrome_115_PQ_PSK,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}

var chrome111 = ClientProfile{
	clientHelloID: tls.HelloChrome_111,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}

var chrome110 = ClientProfile{
	clientHelloID: tls.HelloChrome_110,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}

var chrome109 = ClientProfile{
	clientHelloID: tls.HelloChrome_109,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingEnablePush:           0,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingEnablePush,
		http2.SettingMaxConcurrentStreams,
		http2.SettingInitialWindowSize,
		http2.SettingMaxHeaderListSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
		pseudoHeaderPath,
	},
	connectionFlow: connectionFlow15663105,
}
