package main

import (
	"context"
	"errors"
	"testing"
)

type stubApplication struct {
	err error
}

func (s stubApplication) Run(context.Context) error {
	return s.err
}

func TestRunBuildFailure(t *testing.T) {
	expectedErr := errors.New("build failed")
	err := run(context.Background(), func() (applicationRunner, error) {
		return nil, expectedErr
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected build error %v, got %v", expectedErr, err)
	}
}

func TestRunApplicationFailure(t *testing.T) {
	expectedErr := errors.New("run failed")
	err := run(context.Background(), func() (applicationRunner, error) {
		return stubApplication{err: expectedErr}, nil
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected run error %v, got %v", expectedErr, err)
	}
}

func TestRunSuccess(t *testing.T) {
	if err := run(context.Background(), func() (applicationRunner, error) {
		return stubApplication{}, nil
	}); err != nil {
		t.Fatalf("expected run success, got %v", err)
	}
}
