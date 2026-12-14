package main

import (
	"reflect"
	"slices"
	"strings"

	upprofiles "github.com/bogdanfinn/tls-client/profiles"
	"golang.org/x/net/http2"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog/catalog"
)

func Convert(upstream map[string]upprofiles.ClientProfile) map[string]profilecatalog.ClientProfile {
	out := make(map[string]profilecatalog.ClientProfile, len(upstream))
	for name, up := range upstream {
		out[name] = convertProfile(up)
	}
	return out
}

func HTTP3StateNames(upstream map[string]upprofiles.ClientProfile) []string {
	var names []string
	for name, up := range upstream {
		if len(up.GetHttp3Settings()) > 0 || len(up.GetHttp3SettingsOrder()) > 0 ||
			len(up.GetHttp3PseudoHeaderOrder()) > 0 || up.GetHttp3SendGreaseFrames() {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func collapseAliases(families map[string][]catalog.Profile, checkedIn map[string]bool) (map[string][]catalog.Profile, []string) {
	out := make(map[string][]catalog.Profile, len(families))
	var collapsed []string
	for client, ps := range families {
		var kept []catalog.Profile
		for _, p := range ps {
			dup := -1
			for i := range kept {
				a, b := kept[i], p
				a.Name, b.Name = "", ""
				if reflect.DeepEqual(a, b) {
					dup = i
					break
				}
			}
			if dup == -1 {
				kept = append(kept, p)
				continue
			}
			keep := kept[dup].Name
			if !checkedIn[keep] && checkedIn[p.Name] {
				kept[dup].Name = p.Name
				keep = p.Name
			}
			collapsed = append(collapsed, p.Name+" -> "+keep)
		}
		slices.SortFunc(kept, func(a, b catalog.Profile) int { return strings.Compare(a.Name, b.Name) })
		out[client] = kept
	}
	slices.Sort(collapsed)
	return out, collapsed
}

func convertProfile(up upprofiles.ClientProfile) profilecatalog.ClientProfile {
	settings := make(map[http2.SettingID]uint32, len(up.GetSettings()))
	for id, value := range up.GetSettings() {
		settings[http2.SettingID(id)] = value
	}
	order := make([]http2.SettingID, len(up.GetSettingsOrder()))
	for i, id := range up.GetSettingsOrder() {
		order[i] = http2.SettingID(id)
	}

	var headerPriority *http2.PriorityParam
	if hp := up.GetHeaderPriority(); hp != nil {
		headerPriority = &http2.PriorityParam{StreamDep: hp.StreamDep, Exclusive: hp.Exclusive, Weight: hp.Weight}
	}

	priorities := make([]profilecatalog.Priority, 0, len(up.GetPriorities()))
	for _, p := range up.GetPriorities() {
		priorities = append(priorities, profilecatalog.Priority{
			StreamID:      p.StreamID,
			PriorityParam: http2.PriorityParam{StreamDep: p.PriorityParam.StreamDep, Exclusive: p.PriorityParam.Exclusive, Weight: p.PriorityParam.Weight},
		})
	}

	return profilecatalog.NewClientProfile(
		up.GetClientHelloId(),
		settings,
		order,
		up.GetPseudoHeaderOrder(),
		up.GetConnectionFlow(),
		priorities,
		headerPriority,
		up.GetStreamID(),
		up.GetAllowHTTP(),
	)
}

func ExtractUpstream(checkedIn map[string]bool) (map[string][]catalog.Profile, []string, error) {
	families, err := catalog.ExtractProfiles(Convert(upprofiles.MappedTLSClients))
	if err != nil {
		return nil, nil, err
	}
	kept, collapsed := collapseAliases(families, checkedIn)
	return kept, collapsed, nil
}
