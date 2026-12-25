package lumo

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func collectEntries(t *testing.T, minLevel Level, f func()) []Entry {
	t.Helper()

	var entries []Entry
	SetHook(minLevel, func(e Entry) { entries = append(entries, e) })
	defer SetHook(LevelWarn, nil)

	captureLog(f)
	return entries
}

func TestHookReceivesWarningsAndErrors(t *testing.T) {
	cause := errors.New("disk full")

	entries := collectEntries(t, LevelDebug, func() {
		EnableDebug()
		Debug("ignored")
		Info("ignored: %v", cause)
		Warn("no error here")
		Error("Failed to save %s: %v", "file", WrapError(cause).Include("path", "/tmp").Include("path", "/var"))
		Error(cause)
	})

	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}

	if entries[0].Level != LevelWarn || entries[0].Err != nil {
		t.Errorf("warning = %+v", entries[0])
	}

	if entries[1].Level != LevelError || !errors.Is(entries[1].Err, cause) {
		t.Errorf("error = %+v", entries[1])
	}

	if path, ok := entries[1].Value("path"); !ok || path != "/var" {
		t.Errorf("path = %v, %t, want the newest value", path, ok)
	}

	if _, ok := entries[1].Value("unknown"); ok {
		t.Error("found a label that was never included")
	}

	if entries[2].Err != cause {
		t.Errorf("bare error = %v", entries[2].Err)
	}
}

func TestHookKnowsCaller(t *testing.T) {
	entries := collectEntries(t, LevelWarn, func() {
		Warn("with a warning")
		Error("with a captured stack")
		Error("with the stack of the error: %v", WrapString("broken"))
	})

	for i, entry := range entries {
		if name := entry.Function(); !strings.Contains(name, "lumo.TestHookKnowsCaller") {
			t.Errorf("entry %d was logged by %q", i, name)
		}
	}

	if name := (Entry{}).Function(); name != "" {
		t.Errorf("empty entry was logged by %q", name)
	}
}

func TestHookMinimumLevelAndRemoval(t *testing.T) {
	entries := collectEntries(t, LevelError, func() {
		Warn("below the level")
		Error("reported")
		SetHook(LevelError, nil)
		Error("after removal")
	})

	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
}

func TestHookIsSafeWhileLogging(t *testing.T) {
	var count atomic.Int64
	defer SetHook(LevelWarn, nil)

	captureLog(func() {
		SetHook(LevelWarn, func(Entry) { count.Add(1) })

		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for range 200 {
					Warn("busy")
					SetHook(LevelWarn, func(Entry) { count.Add(1) })
				}
			})
		}
		wg.Wait()
	})

	if got := count.Load(); got != 1600 {
		t.Fatalf("counted %d entries, want 1600", got)
	}
}

func BenchmarkErrorWithHook(b *testing.B) {
	Close()
	resetLoggerForTest()
	ChangeOutput(io.Discard)
	SetHook(LevelWarn, func(e Entry) {
		_, _ = e.Value("server_id")
		_ = e.Function()
	})
	defer func() {
		SetHook(LevelWarn, nil)
		Close()
		ChangeOutput(os.Stdout)
	}()

	err := errors.New("connection reset by peer")
	b.ReportAllocs()
	for b.Loop() {
		Error("Failed to connect: %v", err)
	}
}

func BenchmarkErrorWithoutHook(b *testing.B) {
	Close()
	resetLoggerForTest()
	ChangeOutput(io.Discard)
	defer func() {
		Close()
		ChangeOutput(os.Stdout)
	}()

	err := errors.New("connection reset by peer")
	b.ReportAllocs()
	for b.Loop() {
		Error("Failed to connect: %v", err)
	}
}
