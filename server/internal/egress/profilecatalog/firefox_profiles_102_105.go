package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

var firefox105 = ClientProfile{
	clientHelloID: tls.HelloFirefox_105,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:   headerTableSize64KiB,
		http2.SettingInitialWindowSize: initialWindowSize128KiB,
		http2.SettingMaxFrameSize:      maxFrameSize16KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingInitialWindowSize,
		http2.SettingMaxFrameSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow12517377,
	headerPriority: &http2.PriorityParam{
		StreamDep: priorityStreamID13,
		Exclusive: false,
		Weight:    priorityWeight41,
	},
	priorities: []Priority{
		{StreamID: priorityStreamID3, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight200,
		}},
		{StreamID: priorityStreamID5, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight100,
		}},
		{StreamID: priorityStreamID7, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID9, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID7,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID11, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID3,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID13, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight240,
		}},
	},
}

var firefox104 = ClientProfile{
	clientHelloID: tls.HelloFirefox_104,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:   headerTableSize64KiB,
		http2.SettingInitialWindowSize: initialWindowSize128KiB,
		http2.SettingMaxFrameSize:      maxFrameSize16KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingInitialWindowSize,
		http2.SettingMaxFrameSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow12517377,
	headerPriority: &http2.PriorityParam{
		StreamDep: priorityStreamID13,
		Exclusive: false,
		Weight:    priorityWeight41,
	},
	priorities: []Priority{
		{StreamID: priorityStreamID3, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight200,
		}},
		{StreamID: priorityStreamID5, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight100,
		}},
		{StreamID: priorityStreamID7, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID9, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID7,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID11, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID3,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID13, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight240,
		}},
	},
}

var firefox102 = ClientProfile{
	clientHelloID: tls.HelloFirefox_102,
	settings: map[http2.SettingID]uint32{
		http2.SettingHeaderTableSize:   headerTableSize64KiB,
		http2.SettingInitialWindowSize: initialWindowSize128KiB,
		http2.SettingMaxFrameSize:      maxFrameSize16KiB,
	},
	settingsOrder: []http2.SettingID{
		http2.SettingHeaderTableSize,
		http2.SettingInitialWindowSize,
		http2.SettingMaxFrameSize,
	},
	pseudoHeaderOrder: []string{
		pseudoHeaderMethod,
		pseudoHeaderPath,
		pseudoHeaderAuthority,
		pseudoHeaderScheme,
	},
	connectionFlow: connectionFlow12517377,
	headerPriority: &http2.PriorityParam{
		StreamDep: priorityStreamID13,
		Exclusive: false,
		Weight:    priorityWeight41,
	},
	priorities: []Priority{
		{StreamID: priorityStreamID3, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight200,
		}},
		{StreamID: priorityStreamID5, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight100,
		}},
		{StreamID: priorityStreamID7, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID9, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID7,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID11, PriorityParam: http2.PriorityParam{
			StreamDep: priorityStreamID3,
			Exclusive: false,
			Weight:    0,
		}},
		{StreamID: priorityStreamID13, PriorityParam: http2.PriorityParam{
			StreamDep: 0,
			Exclusive: false,
			Weight:    priorityWeight240,
		}},
	},
}
