package receipt

import (
	"context"
	"crypto/hmac"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"time"
)

func (s *Service) FinishRequest(ctx context.Context, deploymentID, id, requestID string, consumed bool) error {
	if !validID(id) || requestID == "" {
		return ErrInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.records.Load(ctx, deploymentID, id)
	if err != nil {
		return err
	}

	if record.State != StateAssigned || record.AssignedRequestID != requestID {
		return ErrConflict
	}

	if consumed {
		record.State = StateConsumed

		s.consumed.Add(1)
	} else {
		record.State = StateVerified
	}

	record.AssignedRequestID = ""
	record.AssignmentExpiresAt = time.Time{}
	record.UpdatedAt = s.cfg.Now().UTC()

	return s.records.Save(ctx, record)
}

func (s *Service) OpenAssigned(ctx context.Context, id, deploymentID, requestID, expires, signature string) (io.ReadCloser, Record, error) {
	expiresMS, err := validateAssignmentSignature(s, id, deploymentID, requestID, expires, signature)
	if err != nil {
		return nil, Record{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.records.Load(ctx, deploymentID, id)
	if err != nil {
		return nil, Record{}, err
	}

	if record.State != StateAssigned || record.AssignedRequestID != requestID || record.AssignmentExpiresAt.UnixMilli() != expiresMS {
		return nil, Record{}, ErrUnauthorized
	}

	r, _, err := s.store.Open(ctx, bodyKey(deploymentID, id))
	if err != nil {
		return nil, Record{}, fmt.Errorf("open assigned receipt: %w", err)
	}

	return r, record, nil
}

func validateAssignmentSignature(s *Service, id, deploymentID, requestID, expires, signature string) (int64, error) {
	if !validAssignmentInput(id, deploymentID, requestID) {
		return 0, ErrUnauthorized
	}

	expiresMS, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || !s.cfg.Now().Before(time.UnixMilli(expiresMS)) {
		return 0, ErrUnauthorized
	}

	values := url.Values{"deployment_id": {deploymentID}, "request_id": {requestID}, "expires": {expires}}
	if !hmac.Equal([]byte(signature), []byte(s.signature(id, values))) {
		return 0, ErrUnauthorized
	}

	return expiresMS, nil
}

func validAssignmentInput(id, deploymentID, requestID string) bool {
	return validID(id) && deploymentID != "" && requestID != ""
}

func (s *Service) OpenResponse(ctx context.Context, deploymentID, id string) (io.ReadCloser, Record, error) {
	if !validID(id) {
		return nil, Record{}, ErrInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.records.Load(ctx, deploymentID, id)
	if err != nil {
		return nil, Record{}, err
	}

	if record.Direction != DirectionResponse || (record.State != StateVerified && record.State != StateConsumed) || s.expired(record) {
		return nil, Record{}, ErrConflict
	}

	r, _, err := s.store.Open(ctx, bodyKey(deploymentID, id))
	if err != nil {
		return nil, Record{}, fmt.Errorf("open response receipt: %w", err)
	}

	return r, record, nil
}
