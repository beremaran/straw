package cli

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	sdk "git.kwilabs.net/straw/straw-monorepo/sdks/go"
)

func runRequest(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet(commandRequest, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	baseURL := flags.String("base-url", envOr("STRAW_BASE_URL", defaultBaseURL), "Control base URL")
	token := flags.String("token", os.Getenv("STRAW_AUTH_TOKEN"), "deployment bearer token")
	method := flags.String("method", http.MethodGet, "upstream HTTP method")
	targetURL := flags.String("url", "", "absolute upstream URL")
	bodyFile := flags.String("body-file", "", "file to send as the upstream body")
	receiptID := flags.String("receipt-id", "", "verified request receipt to send as the upstream body")
	responseBodyMode := flags.String("response-body-mode", "", "inline_base64 or receipt")
	timeoutMS := flags.Uint64("timeout-ms", 0, "request timeout in milliseconds")
	fingerprint := flags.String("fingerprint-profile", "", "outbound TLS fingerprint profile")
	replayable := flags.Bool("replayable", false, "permit transport retry when the operation is safe to replay")
	routeCountry := flags.String("route-country", "", "required worker country")
	routeRegion := flags.String("route-region", "", "required worker region")
	routeIPType := flags.String("route-ip-type", "", "required worker IP type")
	stickySessionID := flags.String("sticky-session-id", "", "sticky worker session identifier")

	var routeTags stringListFlag
	flags.Var(&routeTags, "route-tag", "required worker tag; repeatable")

	var headers headerFlags
	flags.Var(&headers, "header", "upstream header as Name: value")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("parse request flags: %w", err)
	}

	if *targetURL == "" {
		return errMethodURL
	}

	responseMode, err := parseResponseBodyMode(*responseBodyMode)
	if err != nil {
		return fmt.Errorf("invalid --response-body-mode: %w", err)
	}

	request := sdk.Request{
		Method: *method, URL: *targetURL, TimeoutMs: *timeoutMS,
		FingerprintProfile: *fingerprint, ResponseBodyMode: responseMode,
		Replayable: replayableFlagValue(flags, replayable),
		Routing:    routingHints(routeTags, *routeCountry, *routeRegion, *routeIPType, *stickySessionID),
	}

	request.Headers, err = encodeHeaders(headers)
	if err != nil {
		return err
	}

	err = setRequestBody(&request, *bodyFile, *receiptID)
	if err != nil {
		return err
	}

	return sendRequest(ctx, *baseURL, *token, request, stdout)
}

func parseResponseBodyMode(value string) (sdk.BodyMode, error) {
	if value == "" {
		return "", nil
	}

	mode, err := sdk.ParseBodyMode(value)
	if err != nil {
		return "", fmt.Errorf("parse response body mode: %w", err)
	}

	return mode, nil
}

func sendRequest(ctx context.Context, baseURL, token string, request sdk.Request, stdout io.Writer) error {
	response, err := sdk.NewClient(baseURL, token).Do(ctx, request)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	err = json.NewEncoder(stdout).Encode(response)
	if err != nil {
		return fmt.Errorf("write response: %w", err)
	}

	return nil
}

func routingHints(tags []string, country, region, ipType, stickySessionID string) *sdk.RoutingHints {
	if len(tags) == 0 && country == "" && region == "" && ipType == "" && stickySessionID == "" {
		return nil
	}

	return &sdk.RoutingHints{Tags: tags, Country: country, Region: region, IPType: ipType, StickySessionID: stickySessionID}
}

func setRequestBody(request *sdk.Request, bodyFile, receiptID string) error {
	if bodyFile != "" && receiptID != "" {
		return errBodyConflict
	}

	if receiptID != "" {
		request.Body = &sdk.RequestBody{Mode: sdk.BodyModeReceipt, ReceiptID: receiptID}

		return nil
	}

	if bodyFile == "" {
		return nil
	}

	body, err := readBody(bodyFile)
	if err != nil {
		return fmt.Errorf("read body file: %w", err)
	}

	request.Body = &sdk.RequestBody{Mode: sdk.BodyModeInlineBase64, DataBase64: base64.StdEncoding.EncodeToString(body)}

	return nil
}

func readBody(path string) ([]byte, error) {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = file.Close() }()

	body, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	return body, nil
}
