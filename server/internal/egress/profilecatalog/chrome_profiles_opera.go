package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var opera90 = ClientProfile{
	clientHelloID: tls.HelloOpera_90,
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

var opera91 = ClientProfile{
	clientHelloID: tls.HelloOpera_91,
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

var opera89 = ClientProfile{
	clientHelloID: tls.HelloOpera_89,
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
