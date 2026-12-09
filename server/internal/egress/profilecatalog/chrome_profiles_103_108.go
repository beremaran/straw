package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var chrome108 = ClientProfile{
	clientHelloID: tls.HelloChrome_108,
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

var chrome107 = ClientProfile{
	clientHelloID: tls.HelloChrome_107,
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

var chrome106 = ClientProfile{
	clientHelloID: tls.HelloChrome_106,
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

var chrome105 = ClientProfile{
	clientHelloID: tls.HelloChrome_105,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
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

var chrome104 = ClientProfile{
	clientHelloID: tls.HelloChrome_104,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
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

var chrome103 = ClientProfile{
	clientHelloID: tls.HelloChrome_103,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:      headerTableSize64KiB,
		http2.SettingMaxConcurrentStreams: maxConcurrentStreams1000,
		http2.SettingInitialWindowSize:    initialWindowSize6MiB,
		http2.SettingMaxHeaderListSize:    maxHeaderListSize256KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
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
