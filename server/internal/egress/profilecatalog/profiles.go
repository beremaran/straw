package profilecatalog

import (
	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"
)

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
