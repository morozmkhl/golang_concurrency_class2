package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

var poolTestSpecs = []JobSpec{
	{Kind: KindParse, ID: 10},
	{Kind: KindReport, ID: 7},
	{Kind: KindStore, ID: 42},
	{Kind: KindFetch, ID: 0},
	{Kind: KindParse, ID: 99},
}

var poolWant = []string{
	"parse:10",
	"report:7",
	"store:42",
	"fetch:0",
	"parse:99",
}

func TestProcessWithPoolGolden(t *testing.T) {
	ctx := context.Background()
	got, err := ProcessWithPool(ctx, poolTestSpecs, 3, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, poolWant) {
		t.Fatalf("got %v, want %v", got, poolWant)
	}
}

func TestProcessWithPoolWorkersInvalid(t *testing.T) {
	_, err := ProcessWithPool(context.Background(), poolTestSpecs, 0, 1)
	if err == nil {
		t.Fatal("expected error for workers < 1")
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal("wrong error type")
	}
}

func TestProcessWithPoolCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := ProcessWithPool(ctx, poolTestSpecs, 2, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want Canceled, got %v", err)
	}
}

func TestProcessWithPoolCancelWhileRunning(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	// Много коротких джоб: отмена в середине должна вернуть ctx.Err(), не зависнуть.
	many := make([]JobSpec, 40)
	for i := range many {
		many[i] = JobSpec{Kind: JobKind(i % 4), ID: i}
	}
	go func() {
		time.Sleep(25 * time.Millisecond)
		cancel()
	}()
	_, err := ProcessWithPool(ctx, many, 4, 4)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want Canceled, got %v", err)
	}
}

func TestProcessWithPoolUnbufferedJobs(t *testing.T) {
	got, err := ProcessWithPool(context.Background(), poolTestSpecs, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, poolWant) {
		t.Fatalf("got %v, want %v", got, poolWant)
	}
}

func TestProcessWithPoolEmptySpecs(t *testing.T) {
	got, err := ProcessWithPool(context.Background(), nil, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("want empty slice, got %#v", got)
	}
}

func TestProcessWithPoolDeadlineExceeded(t *testing.T) {
	// Джобы по 10ms; таймаут до завершения работ — ожидаем DeadlineExceeded, без зависания.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
	defer cancel()
	many := make([]JobSpec, 50)
	for i := range many {
		many[i] = JobSpec{Kind: JobKind(i % 4), ID: i}
	}
	_, err := ProcessWithPool(ctx, many, 4, 4)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want DeadlineExceeded, got %v", err)
	}
}

func TestProcessWithPoolCancelSlowJobsDoesNotHang(t *testing.T) {
	// Много воркеров и джоб: отмена после старта не должна приводить к дедлоку.
	ctx, cancel := context.WithCancel(context.Background())
	many := make([]JobSpec, 30)
	for i := range many {
		many[i] = JobSpec{Kind: JobKind(i % 4), ID: i}
	}
	go func() {
		time.Sleep(15 * time.Millisecond)
		cancel()
	}()
	errCh := make(chan error, 1)
	go func() {
		_, err := ProcessWithPool(ctx, many, 8, 2)
		errCh <- err
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("want Canceled, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ProcessWithPool did not return after cancel (possible deadlock)")
	}
}
