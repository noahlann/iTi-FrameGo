package scheduler

import (
	"context"
	"testing"
)

func TestRegistryRegisterGetList(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("b.task", func(ctx context.Context, tc *TaskContext) error { return nil }, &HandlerMeta{Name: "B"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("a.task", func(ctx context.Context, tc *TaskContext) error { return nil }, &HandlerMeta{Name: "A"}); err != nil {
		t.Fatal(err)
	}

	if !r.Exists("a.task") || !r.Exists("b.task") {
		t.Fatal("expected registered handlers to exist")
	}
	if _, ok := r.Get("a.task"); !ok {
		t.Fatal("expected handler to be retrievable")
	}
	list := r.List()
	if len(list) != 2 {
		t.Fatalf("unexpected list length: %d", len(list))
	}
	if list[0].Key != "a.task" || list[1].Key != "b.task" {
		t.Fatalf("expected sorted list, got %+v", list)
	}
}

func TestRegistryDuplicateReturnsError(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("dup.task", func(ctx context.Context, tc *TaskContext) error { return nil }, nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("dup.task", func(ctx context.Context, tc *TaskContext) error { return nil }, nil); err == nil {
		t.Fatal("expected duplicate register to return error")
	}
}

func TestMustRegisterDuplicatePanics(t *testing.T) {
	r := NewRegistry()
	r.MustRegister("dup.task", func(ctx context.Context, tc *TaskContext) error { return nil }, nil)
	defer func() {
		if recover() == nil {
			t.Fatal("expected MustRegister duplicate to panic")
		}
	}()
	r.MustRegister("dup.task", func(ctx context.Context, tc *TaskContext) error { return nil }, nil)
}
