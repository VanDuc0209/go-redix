package redix

import (
	"context"
	"errors"
	"testing"
)

func TestChainOrderExecution(t *testing.T) {
	var order []string

	m1 := func(next Handler) Handler {
		return func(info *CommandInfo) *Result {
			order = append(order, "m1-before")
			result := next(info)
			order = append(order, "m1-after")
			return result
		}
	}

	m2 := func(next Handler) Handler {
		return func(info *CommandInfo) *Result {
			order = append(order, "m2-before")
			result := next(info)
			order = append(order, "m2-after")
			return result
		}
	}

	m3 := func(next Handler) Handler {
		return func(info *CommandInfo) *Result {
			order = append(order, "m3-before")
			result := next(info)
			order = append(order, "m3-after")
			return result
		}
	}

	base := func(info *CommandInfo) *Result {
		order = append(order, "handler")
		return &Result{Val: "ok"}
	}

	chain := Chain(m1, m2, m3)
	handler := chain(base)
	handler(&CommandInfo{Ctx: context.Background(), Cmd: "GET"})

	expected := []string{
		"m1-before", "m2-before", "m3-before",
		"handler",
		"m3-after", "m2-after", "m1-after",
	}

	if len(order) != len(expected) {
		t.Fatalf("expected %d calls, got %d: %v", len(expected), len(order), order)
	}

	for i, exp := range expected {
		if order[i] != exp {
			t.Errorf("position %d: expected %q, got %q", i, exp, order[i])
		}
	}
}

func TestChainEmpty(t *testing.T) {
	base := func(info *CommandInfo) *Result {
		return &Result{Val: "ok"}
	}

	chain := Chain()
	handler := chain(base)
	result := handler(&CommandInfo{Ctx: context.Background(), Cmd: "GET"})

	if result.Val != "ok" {
		t.Errorf("expected 'ok', got %v", result.Val)
	}
}

func TestChainPropagatesError(t *testing.T) {
	expectedErr := errors.New("test error")

	errMiddleware := func(next Handler) Handler {
		return func(info *CommandInfo) *Result {
			return &Result{Err: expectedErr}
		}
	}

	base := func(info *CommandInfo) *Result {
		t.Fatal("base handler should not be called")
		return nil
	}

	chain := Chain(errMiddleware)
	handler := chain(base)
	result := handler(&CommandInfo{Ctx: context.Background(), Cmd: "SET"})

	if result.Err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, result.Err)
	}
}

func TestCommandInfoIsReadField(t *testing.T) {
	info := &CommandInfo{
		Ctx:    context.Background(),
		Cmd:    "GET",
		IsRead: true,
	}

	if !info.IsRead {
		t.Error("expected IsRead to be true for GET command")
	}

	info.Cmd = "SET"
	info.IsRead = false
	if info.IsRead {
		t.Error("expected IsRead to be false for SET command")
	}
}
