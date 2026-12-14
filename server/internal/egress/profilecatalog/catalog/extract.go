package catalog

import (
	"fmt"
	"sort"

	tls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

func ExtractCatalogue() (map[string][]Profile, error) {
	return ExtractProfiles(profilecatalog.MappedTLSClients)
}

func ExtractProfiles(profiles map[string]profilecatalog.ClientProfile) (map[string][]Profile, error) {
	cipherNames := cipherNames()
	curveNames := curveNames()
	schemeNames := signatureSchemeNames()
	versionNames := versionNames()
	pointNames := pointNames()
	compressionNames := compressionNames()
	certCompressionNames := certCompressionNames()
	pskModeNames := pskModeNames()
	renegNames := renegNames()
	hkdfNames := hkdfNames()
	aeadNames := aeadNames()
	settingNames := settingIDNames()

	families := make(map[string][]Profile)
	for name, profile := range profiles {
		p, err := extractProfile(name, profile, cipherNames, curveNames, schemeNames, versionNames, pointNames, compressionNames, certCompressionNames, pskModeNames, renegNames, hkdfNames, aeadNames, settingNames)
		if err != nil {
			return nil, fmt.Errorf("extract %s: %w", name, err)
		}
		families[p.Client] = append(families[p.Client], p)
	}

	for client := range families {
		ps := families[client]
		sort.Slice(ps, func(i, j int) bool { return ps[i].Name < ps[j].Name })
	}
	return families, nil
}

func extractProfile(
	name string,
	profile profilecatalog.ClientProfile,
	cipherNames map[uint16]string,
	curveNames map[uint16]string,
	schemeNames map[uint16]string,
	versionNames map[uint16]string,
	pointNames map[uint8]string,
	compressionNames map[uint8]string,
	certCompressionNames map[uint16]string,
	pskModeNames map[uint8]string,
	renegNames map[tls.RenegotiationSupport]string,
	hkdfNames map[uint16]string,
	aeadNames map[uint16]string,
	settingNames map[http2.SettingID]string,
) (Profile, error) {
	id := profile.GetClientHelloID()

	spec, err := id.ToSpec()
	if err != nil {
		spec, err = tls.UTLSIdToSpec(id)
	}
	if err != nil {
		return Profile{}, fmt.Errorf("resolve %s: %w", name, err)
	}

	ciphers := make([]Typed, 0, len(spec.CipherSuites))
	for _, c := range spec.CipherSuites {
		ciphers = append(ciphers, Typed{Value: int(c), Name: nameFor(cipherNames, c)})
	}

	compressions := make([]Typed, 0, len(spec.CompressionMethods))
	for _, c := range spec.CompressionMethods {
		compressions = append(compressions, Typed{Value: int(c), Name: nameFor(compressionNames, c)})
	}

	extensions := make([]Extension, 0, len(spec.Extensions))
	for _, ext := range spec.Extensions {
		e, err := extractExtension(ext, curveNames, schemeNames, versionNames, pointNames, certCompressionNames, pskModeNames, renegNames, hkdfNames, aeadNames)
		if err != nil {
			return Profile{}, err
		}
		extensions = append(extensions, e)
	}

	settings, err := extractSettings(profile, settingNames)
	if err != nil {
		return Profile{}, err
	}

	http2spec := HTTP2Spec{
		Settings:          settings,
		PseudoHeaderOrder: append([]string(nil), profile.GetPseudoHeaderOrder()...),
		ConnectionFlow:    profile.GetConnectionFlow(),
	}

	if hp := profile.GetHeaderPriority(); hp != nil {
		http2spec.HeaderPriority = &PrioritySpec{
			StreamDep: hp.StreamDep,
			Weight:    hp.Weight,
			Exclusive: hp.Exclusive,
		}
	}

	for _, pr := range profile.GetPriorities() {
		http2spec.Priorities = append(http2spec.Priorities, PrioritySpec{
			StreamID:  pr.StreamID,
			StreamDep: pr.PriorityParam.StreamDep,
			Weight:    pr.PriorityParam.Weight,
			Exclusive: pr.PriorityParam.Exclusive,
		})
	}

	var seed []byte
	if id.Seed != nil {
		seed = append([]byte(nil), id.Seed[:]...)
	}

	return Profile{
		Name:        name,
		Client:      id.Client,
		Version:     id.Version,
		RandomOrder: id.RandomExtensionOrder,
		Seed:        seed,
		StreamID:    profile.GetStreamID(),
		AllowHTTP:   profile.GetAllowHTTP(),
		TLS: TLSSpec{
			CipherSuites:       ciphers,
			CompressionMethods: compressions,
			Extensions:         extensions,
		},
		HTTP2: http2spec,
	}, nil
}

func extractSettings(profile profilecatalog.ClientProfile, settingNames map[http2.SettingID]string) ([]Setting, error) {
	order := profile.GetSettingsOrder()
	values := profile.GetSettings()

	settings := make([]Setting, 0, len(order))
	for _, id := range order {
		v, ok := values[id]
		if !ok {
			return nil, fmt.Errorf("setting %v in order has no value", int(id))
		}
		settings = append(settings, Setting{ID: int(id), Name: nameFor(settingNames, id), Value: v})
	}
	return settings, nil
}
