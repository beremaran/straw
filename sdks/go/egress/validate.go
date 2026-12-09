package egress

import (
	"fmt"
	"strings"
)

func ValidateMaxPayload(maxPayloadBytes *uint64, maxFrameDataBytes, maxInlineRequestBodyBytes, maxInlineResponseBodyBytes uint64) error {
	if maxPayloadBytes == nil {
		return nil
	}

	if *maxPayloadBytes <= payloadSafetyMargin {
		return fmt.Errorf("%w: %d <= %d", errMaxPayloadTooSmall, *maxPayloadBytes, payloadSafetyMargin)
	}

	limit := max(maxInlineRequestBodyBytes, maxFrameDataBytes)

	limit = max(limit, maxInlineResponseBodyBytes)
	if limit > *maxPayloadBytes-payloadSafetyMargin {
		return fmt.Errorf("%w: %d > %d - %d safety margin", errFrameBodyLimitTooLarge, limit, *maxPayloadBytes, payloadSafetyMargin)
	}

	return nil
}

func ValidateServers(servers []string) error {
	if len(servers) == 0 {
		return errNATSServersRequired
	}

	for i, server := range servers {
		if strings.TrimSpace(server) == "" {
			return fmt.Errorf("%w: %d", errNATSServerEmpty, i)
		}
	}

	return nil
}
