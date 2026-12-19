package logingest

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func testEvent(source, msg string) Event {
	return Event{
		Source:  source,
		Level:   "info",
		Message: msg,
		At:      time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC),
	}
}

func TestAddRejectsInvalidEvent(t *testing.T) {
	s := NewStore()
	bad := testEvent("", "no source")

	err := s.Add(bad)
	if !errors.Is(err, ErrInvalidEvent) {
		t.Errorf("Add(invalid) = %v, want an error wrapping ErrInvalidEvent", err)
	}
	if s.Len() != 0 {
		t.Errorf("store kept a rejected event: Len() = %d, want 0", s.Len())
	}
}

func TestAddAndBySource(t *testing.T) {
	s := NewStore()
	for i := range 3 {
		if err := s.Add(testEvent("api", fmt.Sprintf("msg %d", i))); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := s.Add(testEvent("worker", "other")); err != nil {
		t.Fatalf("Add: %v", err)
	}

	got := s.BySource("api")
	if len(got) != 3 {
		t.Fatalf("BySource(\"api\") returned %d events, want 3", len(got))
	}
	for i, e := range got {
		if want := fmt.Sprintf("msg %d", i); e.Message != want {
			t.Errorf("event %d message = %q, want %q (order must be preserved)", i, e.Message, want)
		}
	}
	if s.Len() != 4 {
		t.Errorf("Len() = %d, want 4", s.Len())
	}
}

func TestBySourceUnknownReturnsEmptyNotNil(t *testing.T) {
	s := NewStore()
	got := s.BySource("nobody")
	if got == nil {
		t.Error("BySource(unknown) = nil, want an empty slice")
	}
	if len(got) != 0 {
		t.Errorf("BySource(unknown) returned %d events, want 0", len(got))
	}
}

// 调用方绝不能通过拿到的切片反过来触及存储内部。
func TestBySourceReturnsACopy(t *testing.T) {
	s := NewStore()
	if err := s.Add(testEvent("api", "original")); err != nil {
		t.Fatalf("Add: %v", err)
	}

	got := s.BySource("api")
	if len(got) != 1 {
		t.Fatalf("BySource(\"api\") returned %d events, want 1", len(got))
	}
	got[0].Message = "tampered"

	again := s.BySource("api")
	if len(again) != 1 {
		t.Fatalf("BySource(\"api\") returned %d events on the second call, want 1", len(again))
	}
	if again[0].Message != "original" {
		t.Errorf("mutating the returned slice changed the store: got %q, want %q",
			again[0].Message, "original")
	}
}

// 用 -race 运行。如果不加锁，它会在检查计数之前很久就作为被检测到的数据
// 竞争，或者作为 "concurrent map writes" 致命错误而失败。
func TestStoreIsSafeForConcurrentUse(t *testing.T) {
	s := NewStore()

	const writers, each = 8, 50
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range each {
				if err := s.Add(testEvent(fmt.Sprintf("src-%d", w), fmt.Sprintf("msg %d", i))); err != nil {
					t.Errorf("Add: %v", err)
					return
				}
			}
		})
	}
	// 读取方与写入方并发运行，这样竞态检测器能看到读写重叠，而不仅仅是
	// 两个写入重叠。
	for range writers {
		wg.Go(func() {
			for range each {
				_ = s.BySource("src-0")
				_ = s.Len()
			}
		})
	}
	wg.Wait()

	if got := s.Len(); got != writers*each {
		t.Errorf("Len() = %d, want %d", got, writers*each)
	}
}
