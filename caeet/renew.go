package caeet

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	defaultPollInterval = 2 * time.Second
)

func (c *Client) WaitIssued(ctx context.Context, reqID string) (*RequestStatus, error) {
	for {
		st, err := c.Status(ctx, reqID)
		if err != nil {
			return nil, err
		}
		if err := issued(st, reqID); !errors.Is(err, ErrNotIssued) {
			return st, err
		}
		wait := st.PollAfter
		if wait <= 0 {
			wait = defaultPollInterval
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (c *Client) RenewCertificate(ctx context.Context, store func(*Bundle) error) (*Bundle, error) {
	reqID, err := c.pendingOrNewRequest(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := c.WaitIssued(ctx, reqID); err != nil {
		return nil, err
	}
	return c.download(ctx, reqID, store)
}

func (c *Client) TryRenewCertificate(ctx context.Context, store func(*Bundle) error) (*Bundle, error) {
	reqID, err := c.pendingOrNewRequest(ctx)
	if err != nil {
		return nil, err
	}
	st, err := c.Status(ctx, reqID)
	if err != nil {
		return nil, err
	}
	if err := issued(st, reqID); err != nil {
		return nil, err
	}
	return c.download(ctx, reqID, store)
}

func issued(st *RequestStatus, reqID string) error {
	switch st.State {
	case StateIssued, StateDelivering:
		return nil
	case StateRejected:
		return &RejectedError{RequestID: reqID, Reason: st.RejectedReason}
	case StateInProcess:
		return ErrNotIssued
	default:
		return fmt.Errorf("%w: %s", ErrUnexpectedState, st.State)
	}
}

func (c *Client) download(ctx context.Context, reqID string, store func(*Bundle) error) (*Bundle, error) {
	bundle, err := c.ClaimDownload(ctx, reqID)
	if err != nil {
		return nil, err
	}
	if _, err := bundle.Signer(); err != nil {
		return nil, fmt.Errorf("caeet: downloaded PKCS#12 is unusable: %w", err)
	}
	if err := store(bundle); err != nil {
		return nil, fmt.Errorf("caeet: storing renewed certificate: %w", err)
	}
	if err := c.AckDownload(ctx, reqID); err != nil {
		return bundle, err
	}
	return bundle, nil
}

func (c *Client) pendingOrNewRequest(ctx context.Context) (string, error) {
	pending, err := c.NotFinished(ctx)
	if err != nil {
		return "", err
	}
	if len(pending) > 0 {
		return pending[0], nil
	}
	return c.Renew(ctx)
}
