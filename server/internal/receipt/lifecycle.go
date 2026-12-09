package receipt

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (s *Service) Get(ctx context.Context, deploymentID, id string) (Record, error) {
	if !validID(id) {
		return Record{}, ErrInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.records.Load(ctx, deploymentID, id)
}

func (s *Service) Cancel(ctx context.Context, deploymentID, id string) (Record, error) {
	if !validID(id) {
		return Record{}, ErrInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.records.Load(ctx, deploymentID, id)
	if err != nil {
		return Record{}, err
	}

	if record.State == StateAssigned || record.State == StateConsumed {
		return Record{}, ErrConflict
	}

	record.State = StateCancelled
	record.UpdatedAt = s.cfg.Now().UTC()
	_ = s.deletePayload(ctx, record)

	return record, s.records.Save(ctx, record)
}

func (s *Service) PrepareRequest(ctx context.Context, deploymentID, id, requestID string) (*strawpb.BodyRefFrame, error) {
	if !validAssignmentInput(id, deploymentID, requestID) {
		return nil, ErrInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.records.Load(ctx, deploymentID, id)
	if err != nil {
		return nil, err
	}

	releaseExpiredAssignment(s, &record)

	if !assignmentEligible(s, record) {
		return nil, ErrConflict
	}

	expires := s.cfg.Now().UTC().Add(s.cfg.AssignmentTTL)
	record.State = StateAssigned

	s.assigned.Add(1)

	record.AssignedRequestID = requestID
	record.AssignmentExpiresAt = expires

	record.UpdatedAt = s.cfg.Now().UTC()

	err = s.records.Save(ctx, record)
	if err != nil {
		return nil, err
	}

	values := url.Values{"deployment_id": {deploymentID}, "request_id": {requestID}, "expires": {strconv.FormatInt(expires.UnixMilli(), 10)}}
	values.Set("signature", s.signature(id, values))
	signedURL := strings.TrimRight(s.cfg.DownloadBaseURL, "/") + "/api/v1/receipt-objects/" + url.PathEscape(id) + "?" + values.Encode()

	if record.SizeBytes < 0 {
		return nil, fmt.Errorf("encode receipt size: %w", strconv.ErrSyntax)
	}

	return &strawpb.BodyRefFrame{Ref: &strawpb.BodyRefFrame_S3{S3: &strawpb.S3BodyRef{ObjectKey: "deployment/" + deploymentID + "/request/" + requestID + "/request/" + id, SignedUrl: signedURL, ExpiresUnixMs: expires.UnixMilli()}}, ExpectedSizeBytes: uint64(record.SizeBytes), Sha256Hex: record.SHA256Hex}, nil
}

func releaseExpiredAssignment(s *Service, record *Record) {
	if record.State != StateAssigned || s.cfg.Now().Before(record.AssignmentExpiresAt) {
		return
	}

	record.State = StateVerified
	record.AssignedRequestID = ""
	record.AssignmentExpiresAt = time.Time{}
}

func assignmentEligible(s *Service, record Record) bool {
	return record.Direction == DirectionRequest && record.State == StateVerified && !s.expired(record)
}
