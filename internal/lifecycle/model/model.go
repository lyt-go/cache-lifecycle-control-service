package model

import (
	"context"
	"errors"
	"time"
)

var (
	ErrTemporary = errors.New("temporary backend failure")
	ErrRejected  = errors.New("request rejected")
)

type Request struct {
	ID       string
	Tenant   string
	Payload  []byte
	Deadline time.Time
	Version  int
}

func (r Request) Context(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if r.Deadline.IsZero() {
		return context.WithCancel(parent)
	}
	return context.WithDeadline(parent, r.Deadline)
}

func (r Request) Snapshot() Request {
	copyRequest := Request{
		ID:       r.ID,
		Tenant:   r.Tenant,
		Payload:  append([]byte(nil), r.Payload...),
		Deadline: r.Deadline,
		Version:  r.Version,
	}
	return copyRequest
}

type Result struct {
	Status          string
	Attempts        int
	Writes          int
	Events          int
	AuditStatus     string
	Tenant          string
	Payload         string
	BackgroundCalls int
	Released        bool
	CacheVisible    bool
	Error           error
}

type VersionedState struct {
	Status  string
	Version int
}

func (s VersionedState) Accept(next VersionedState) bool {
	return next.Version >= s.Version
}

type Validator interface {
	Validate(Request) error
}

type RequiredTenantValidator struct{}

func (*RequiredTenantValidator) Validate(request Request) error {
	if request.Tenant == "" {
		return ErrRejected
	}
	return nil
}

func ValidatorOrNil(enabled bool) Validator {
	if !enabled {
		return nil
	}
	return &RequiredTenantValidator{}
}
