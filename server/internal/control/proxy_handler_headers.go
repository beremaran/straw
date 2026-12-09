package control

import (
	"encoding/base64"
	"net/http"
	"sort"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

const (
	proxyHeaderRouteTags          = "x-straw-route-tags"
	proxyHeaderRouteCountry       = "x-straw-route-country"
	proxyHeaderRouteRegion        = "x-straw-route-region"
	proxyHeaderRouteIPType        = "x-straw-route-ip-type"
	proxyHeaderRouteStickySession = "x-straw-route-sticky-session"
)

func proxyRequestHeadersAndRouting(header http.Header) ([]HeaderPair, RoutingHints, error) {
	routing, err := proxyRoutingHints(header)
	if err != nil {
		return nil, RoutingHints{}, err
	}

	forwarded, err := proxyRequestHeaders(header)
	if err != nil {
		return nil, RoutingHints{}, err
	}

	return forwarded, routing, nil
}

func proxyRoutingHints(header http.Header) (RoutingHints, error) {
	routing := RoutingHints{}

	for _, raw := range proxyHeaderValues(header, proxyHeaderRouteTags) {
		for part := range strings.SplitSeq(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				return RoutingHints{}, invalidRoutingError("routing.tags values must not be empty")
			}

			routing.Tags = append(routing.Tags, part)
		}
	}

	var err *ValidationError

	routing.Country, err = proxySingleRoutingValue(header, proxyHeaderRouteCountry, "routing.country")
	if err != nil {
		return RoutingHints{}, err
	}

	routing.Region, err = proxySingleRoutingValue(header, proxyHeaderRouteRegion, "routing.region")
	if err != nil {
		return RoutingHints{}, err
	}

	routing.IPType, err = proxySingleRoutingValue(header, proxyHeaderRouteIPType, "routing.ip_type")
	if err != nil {
		return RoutingHints{}, err
	}

	routing.StickySessionID, err = proxySingleRoutingValue(header, proxyHeaderRouteStickySession, "routing.sticky_session_id")
	if err != nil {
		return RoutingHints{}, err
	}

	validationErr := validateRoutingHints(&routing)
	if validationErr != nil {
		return RoutingHints{}, validationErr
	}

	return routing, nil
}

func proxySingleRoutingValue(header http.Header, name, field string) (string, *ValidationError) {
	values := proxyHeaderValues(header, name)
	if len(values) == 0 {
		return "", nil
	}

	if len(values) != 1 {
		return "", invalidRoutingError(field + " must be sent once")
	}

	return values[0], nil
}

func proxyHeaderValues(header http.Header, name string) []string {
	keys := make([]string, 0, len(header))
	for key := range header {
		if strings.EqualFold(key, name) {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	var values []string
	for _, key := range keys {
		values = append(values, header[key]...)
	}

	return values
}

func proxyRequestHeaders(header http.Header) ([]HeaderPair, error) {
	connectionHeaders := netpolicy.ConnectionHeaderNames(proxyHeaderValues(header, headerNameConnection))

	keys := make([]string, 0, len(header))
	for name := range header {
		keys = append(keys, name)
	}

	sort.Strings(keys)

	out := make([]HeaderPair, 0, len(header))

	for _, name := range keys {
		if !netpolicy.HeaderAllowed(name, netpolicy.HeaderProxyRequest, connectionHeaders) {
			continue
		}

		for _, value := range proxyHeaderValues(header, name) {
			out = append(out, HeaderPair{Name: name, Value: base64.StdEncoding.EncodeToString([]byte(value))})
		}
	}

	return validateHeaders(out)
}
