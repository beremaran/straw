package egress

import (
	"errors"

	"golang.org/x/net/http2"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

const (
	profiledDefaultHTTP2StreamID    = 1
	profiledHTTP2Major              = 2
	profiledHTTP2MaxFrameSize       = 16 << 10
	profiledDefaultFlowWindow       = 65535
	profiledDefaultHeaderTableSize  = 4096
	profiledDefaultMaxHeaderList    = 10 << 20
	profiledDefaultConnectionWindow = 15663105
	profiledNextClientStreamIDStep  = 2
	profiledDefaultHeaderWeight     = 255
)

var (
	errProfiledHTTP2GoAway        = errors.New("profiled HTTP/2 GOAWAY")
	errProfiledHTTP2InvalidStatus = errors.New("invalid profiled HTTP/2 response status")
)

type profiledHTTP2Config struct {
	streamID          uint32
	settings          []http2.Setting
	connectionWindow  uint32
	pseudoHeaderOrder []string
	priorities        []profilecatalog.Priority
	headerPriority    http2.PriorityParam
	headerTableSize   uint32
	maxHeaderListSize uint32
}

func newProfiledHTTP2Config(profile profilecatalog.ClientProfile) profiledHTTP2Config {
	settingsMap := profile.GetSettings()
	settingsOrder := profile.GetSettingsOrder()

	settings := make([]http2.Setting, 0, len(settingsOrder))
	for _, id := range settingsOrder {
		settings = append(settings, http2.Setting{ID: id, Val: settingsMap[id]})
	}

	headerTableSize := uint32(profiledDefaultHeaderTableSize)
	if value, ok := settingsMap[http2.SettingHeaderTableSize]; ok {
		headerTableSize = value
	}

	maxHeaderListSize := uint32(profiledDefaultMaxHeaderList)
	if value := settingsMap[http2.SettingMaxHeaderListSize]; value != 0 {
		maxHeaderListSize = value
		if value == ^uint32(0) {
			maxHeaderListSize = 0
		}
	}

	connectionWindow := profile.GetConnectionFlow()
	if connectionWindow == 0 {
		connectionWindow = profiledDefaultConnectionWindow
	}

	streamID := profile.GetStreamID()
	if streamID == 0 {
		streamID = profiledDefaultHTTP2StreamID
	}

	for _, priority := range profile.GetPriorities() {
		streamID = priority.StreamID + profiledNextClientStreamIDStep
	}

	headerPriority := http2.PriorityParam{Exclusive: true, Weight: profiledDefaultHeaderWeight}
	if configured := profile.GetHeaderPriority(); configured != nil {
		headerPriority = *configured
	}

	return profiledHTTP2Config{
		streamID:          streamID,
		settings:          settings,
		connectionWindow:  connectionWindow,
		pseudoHeaderOrder: append([]string(nil), profile.GetPseudoHeaderOrder()...),
		priorities:        append([]profilecatalog.Priority(nil), profile.GetPriorities()...),
		headerPriority:    headerPriority,
		headerTableSize:   headerTableSize,
		maxHeaderListSize: maxHeaderListSize,
	}
}
