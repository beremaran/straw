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

// DefaultClientProfile is the default TLS profile for new clients.
var DefaultClientProfile = chrome146

// Priority is the wire-level HTTP/2 priority frame metadata used by the
// pinned tls-client catalogue. x/net/http2 exposes PriorityParam but not the
// transport-specific wrapper that fhttp used.
type Priority struct {
	PriorityParam http2.PriorityParam
	StreamID      uint32
}

// MappedTLSClients maps public fingerprint names to their TLS and HTTP/2 profiles.
var MappedTLSClients = map[string]ClientProfile{
	"chrome_103":             chrome103,
	"chrome_104":             chrome104,
	"chrome_105":             chrome105,
	"chrome_106":             chrome106,
	"chrome_107":             chrome107,
	"chrome_108":             chrome108,
	"chrome_109":             chrome109,
	"chrome_110":             chrome110,
	"chrome_111":             chrome111,
	"chrome_112":             chrome112,
	"chrome_116_PSK":         chrome116PSK,
	"chrome_116_PSK_PQ":      chrome116PSKPQ,
	"chrome_117":             chrome117,
	"chrome_120":             chrome120,
	"chrome_124":             chrome124,
	"chrome_130_PSK":         chrome130PSK,
	"chrome_131":             chrome131,
	"chrome_131_PSK":         chrome131PSK,
	"chrome_133":             chrome133,
	"chrome_133_PSK":         chrome133PSK,
	"chrome_144":             chrome144,
	"chrome_144_PSK":         chrome144PSK,
	"chrome_146":             chrome146,
	"chrome_146_PSK":         chrome146PSK,
	"brave_146":              brave146,
	"brave_146_PSK":          brave146PSK,
	"safari_15_6_1":          safari1561,
	"safari_16_0":            safari160,
	"safari_ipad_15_6":       safariIPad156,
	"safari_ios_15_5":        safariIOS155,
	"safari_ios_15_6":        safariIOS156,
	"safari_ios_16_0":        safariIOS160,
	"safari_ios_17_0":        safariIOS170,
	"safari_ios_18_0":        safariIOS180,
	"safari_ios_18_5":        safariIOS185,
	"safari_ios_26_0":        safariIOS260,
	"firefox_102":            firefox102,
	"firefox_104":            firefox104,
	"firefox_105":            firefox105,
	"firefox_106":            firefox106,
	"firefox_108":            firefox108,
	"firefox_110":            firefox110,
	"firefox_117":            firefox117,
	"firefox_120":            firefox120,
	"firefox_123":            firefox123,
	"firefox_132":            firefox132,
	"firefox_133":            firefox133,
	"firefox_135":            firefox135,
	"firefox_146_PSK":        firefox146PSK,
	"firefox_147":            firefox147,
	"firefox_147_PSK":        firefox147PSK,
	"firefox_148":            firefox148,
	"opera_89":               opera89,
	"opera_90":               opera90,
	"opera_91":               opera91,
	"zalando_android_mobile": zalandoAndroidMobile,
	"zalando_ios_mobile":     zalandoIOSMobile,
	"nike_ios_mobile":        nikeIOSMobile,
	"nike_android_mobile":    nikeAndroidMobile,
	"cloudscraper":           cloudflareCustom,
	"mms_ios":                mmsIOS,
	"mms_ios_2":              mmsIOS2,
	"mms_ios_3":              mmsIOS3,
	"mesh_ios":               meshIOS,
	"mesh_ios_2":             meshIOS2,
	"mesh_android":           meshAndroid,
	"mesh_android_2":         meshAndroid2,
	"confirmed_ios":          confirmedIOS,
	"confirmed_android":      confirmedAndroid,
	"okhttp4_android_7":      okhttp4Android7,
	"okhttp4_android_8":      okhttp4Android8,
	"okhttp4_android_9":      okhttp4Android9,
	"okhttp4_android_10":     okhttp4Android10,
	"okhttp4_android_11":     okhttp4Android11,
	"okhttp4_android_12":     okhttp4Android12,
	"okhttp4_android_13":     okhttp4Android13,
}

// ClientProfile stores the TLS ClientHello and HTTP/2 settings for one client.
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

// NewClientProfile creates a profile from its TLS and HTTP/2 settings.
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

// GetClientHelloSpec returns this profile's TLS ClientHello specification.
func (c ClientProfile) GetClientHelloSpec() (tls.ClientHelloSpec, error) {
	spec, err := c.clientHelloID.ToSpec()
	if err != nil {
		return tls.ClientHelloSpec{}, fmt.Errorf("build profile ClientHello: %w", err)
	}

	return spec, nil
}

// GetSettings returns this profile's HTTP/2 settings.
func (c ClientProfile) GetSettings() map[http2.SettingID]uint32 {
	return c.settings
}

// GetSettingsOrder returns the order of this profile's HTTP/2 settings.
func (c ClientProfile) GetSettingsOrder() []http2.SettingID {
	return c.settingsOrder
}

// GetConnectionFlow returns this profile's HTTP/2 connection flow value.
func (c ClientProfile) GetConnectionFlow() uint32 {
	return c.connectionFlow
}

// GetPseudoHeaderOrder returns this profile's HTTP/2 pseudo-header order.
func (c ClientProfile) GetPseudoHeaderOrder() []string {
	return c.pseudoHeaderOrder
}

// GetHeaderPriority returns this profile's HTTP/2 header priority.
func (c ClientProfile) GetHeaderPriority() *http2.PriorityParam {
	return c.headerPriority
}

// GetClientHelloID returns this profile's TLS ClientHello identifier.
func (c ClientProfile) GetClientHelloID() tls.ClientHelloID {
	return c.clientHelloID
}

// GetPriorities returns this profile's HTTP/2 stream priorities.
func (c ClientProfile) GetPriorities() []Priority {
	return c.priorities
}

// GetStreamID returns this profile's HTTP/2 stream identifier.
func (c ClientProfile) GetStreamID() uint32 {
	return c.streamID
}

// GetAllowHTTP reports whether this profile permits HTTP.
func (c ClientProfile) GetAllowHTTP() bool {
	return c.allowHTTP
}
