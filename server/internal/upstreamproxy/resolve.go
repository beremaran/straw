package upstreamproxy

import (
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func Resolve(configs []Config, capabilities Capabilities) (map[string]Profile, error) {
	profiles := make(map[string]Profile, len(configs))
	for _, configured := range configs {
		profile, err := resolveProfile(configured, capabilities)
		if err != nil {
			return nil, err
		}

		if _, duplicate := profiles[profile.id]; duplicate {
			return nil, NewProfileError(profile.id, reasonProfileDuplicated, nil)
		}

		profiles[profile.id] = profile
		slog.Info("validated upstream proxy profile", "upstream_proxy_id", profile.id, "endpoint_host", profile.endpointHost, "endpoint_port", profile.endpointPort)
	}

	return profiles, nil
}

func resolveProfile(configured Config, capabilities Capabilities) (Profile, error) {
	if !ValidID(configured.ID) {
		return Profile{}, NewProfileError("", reasonProfileIDInvalid, nil)
	}

	endpoint, err := resolveEndpoint(configured.ID, configured.Endpoint)
	if err != nil {
		return Profile{}, err
	}

	defaults, err := resolveDefaults(configured.ID, configured.Defaults, capabilities)
	if err != nil {
		return Profile{}, err
	}

	auth, err := resolveAuth(configured.ID, configured.Auth)
	if err != nil {
		return Profile{}, err
	}

	profile := Profile{
		id:              configured.ID,
		endpointScheme:  endpoint.Scheme,
		endpointHost:    strings.TrimSuffix(strings.ToLower(endpoint.Hostname()), "."),
		endpointPort:    endpoint.Port(),
		endpointAddress: net.JoinHostPort(endpoint.Hostname(), endpoint.Port()),
		auth:            auth,
		defaults:        defaults,
	}
	if !auth.basic {
		return profile, nil
	}

	_, err = profile.ProxyAuthorization(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		return Profile{}, NewProfileError(configured.ID, reasonDefaultRenderingInvalid, err)
	}

	return profile, nil
}

func resolveEndpoint(profileID, raw string) (*url.URL, error) {
	if raw == "" || len(raw) > maxEndpointBytes {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, nil)
	}

	endpoint, err := url.Parse(raw)
	if err != nil {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, err)
	}

	if !validEndpointLocation(endpoint) {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, nil)
	}

	port, err := strconv.ParseUint(endpoint.Port(), 10, 16)
	if err != nil || port == 0 || !validEndpointURL(endpoint, raw) {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, err)
	}

	return endpoint, nil
}

func validEndpointLocation(endpoint *url.URL) bool {
	validScheme := endpoint.Scheme == "http" || endpoint.Scheme == "https"

	return validScheme && endpoint.Hostname() != "" && endpoint.Port() != ""
}

func validEndpointURL(endpoint *url.URL, raw string) bool {
	validPath := endpoint.Path == "" || endpoint.Path == "/"
	validSuffix := endpoint.RawPath == "" && endpoint.RawQuery == "" && !endpoint.ForceQuery && endpoint.Fragment == ""

	return endpoint.User == nil && validPath && validSuffix && !strings.Contains(raw, "#")
}
