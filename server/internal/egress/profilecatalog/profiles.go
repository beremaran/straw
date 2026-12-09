package profilecatalog

import (
	"fmt"

	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

const (
	clientChrome          = "Chrome"
	clientFirefox         = "Firefox"
	clientIOS             = "iOS"
	clientMMSIOS          = "MMSIos"
	okhttpVersion410      = "4.10.0"
	alpnHTTP11            = "http/1.1"
	pseudoHeaderMethod    = ":method"
	pseudoHeaderAuthority = ":authority"
	pseudoHeaderScheme    = ":scheme"
	pseudoHeaderPath      = ":path"

	headerTableSize64KiB      = 65536
	headerTableSize4KiB       = 4096
	initialWindowSize6MiB     = 6291456
	initialWindowSize2MiB     = 2097152
	initialWindowSize16MiB    = 16777216
	initialWindowSize128KiB   = 131072
	initialWindowSize4MiB     = 4194304
	maxHeaderListSize256KiB   = 262144
	maxFrameSize16KiB         = 16384
	maxConcurrentStreams1000  = 1000
	maxConcurrentStreams100   = 100
	connectionFlow15663105    = 15663105
	connectionFlow12517377    = 12517377
	connectionFlow16711681    = 16711681
	connectionFlow10485760    = 10485760
	connectionFlow10420225    = 10420225
	priorityStreamID3         = 3
	priorityStreamID5         = 5
	priorityStreamID7         = 7
	priorityStreamID9         = 9
	priorityStreamID11        = 11
	priorityStreamID13        = 13
	priorityWeight41          = 41
	priorityWeight200         = 200
	priorityWeight100         = 100
	priorityWeight240         = 240
	priorityWeight255         = 255
	trustAnchorsExtensionID   = 0xca34
	encryptThenMACExtensionID = 22
	fakeRecordSizeLimit       = 0x4001
)

var DefaultClientProfile = chrome146

type Priority struct {
	PriorityParam http2.PriorityParam
	StreamID      uint32
}
type ClientProfile struct {
	clientHelloID     tls.ClientHelloID
	headerPriority    *http2.PriorityParam
	settings          map[http2.SettingID]uint32
	settingsOrder     []http2.SettingID
	priorities        []Priority
	pseudoHeaderOrder []string
	connectionFlow    uint32
	streamID          uint32
	allowHTTP         bool
}

func NewClientProfile(clientHelloID tls.ClientHelloID, settings map[http2.SettingID]uint32, settingsOrder []http2.SettingID, pseudoHeaderOrder []string, connectionFlow uint32, priorities []Priority, headerPriority *http2.PriorityParam, streamID uint32, allowHTTP bool) ClientProfile {
	return ClientProfile{
		clientHelloID:     clientHelloID,
		settings:          settings,
		settingsOrder:     settingsOrder,
		pseudoHeaderOrder: pseudoHeaderOrder,
		connectionFlow:    connectionFlow,
		priorities:        priorities,
		headerPriority:    headerPriority,
		streamID:          streamID,
		allowHTTP:         allowHTTP,
	}
}

func (c ClientProfile) GetClientHelloSpec() (tls.ClientHelloSpec, error) {
	spec, err := c.clientHelloID.ToSpec()
	if err != nil {
		return tls.ClientHelloSpec{}, fmt.Errorf("build profile ClientHello: %w", err)
	}

	return spec, nil
}

func (c ClientProfile) GetSettings() map[http2.SettingID]uint32 {
	return c.settings
}

func (c ClientProfile) GetSettingsOrder() []http2.SettingID {
	return c.settingsOrder
}

func (c ClientProfile) GetConnectionFlow() uint32 {
	return c.connectionFlow
}

func (c ClientProfile) GetPseudoHeaderOrder() []string {
	return c.pseudoHeaderOrder
}

func (c ClientProfile) GetHeaderPriority() *http2.PriorityParam {
	return c.headerPriority
}

func (c ClientProfile) GetClientHelloID() tls.ClientHelloID {
	return c.clientHelloID
}

func (c ClientProfile) GetPriorities() []Priority {
	return c.priorities
}

func (c ClientProfile) GetStreamID() uint32 {
	return c.streamID
}

func (c ClientProfile) GetAllowHTTP() bool {
	return c.allowHTTP
}
