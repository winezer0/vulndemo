package consumer

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/winezer0/processkit/processrunner"
)

const fixtureMessage = "fixture healthy"

// TestPublishedModule exercises the released API without a workspace or local replacement.
func TestPublishedModule(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "lifecycle")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "../process-lifecycle/main.go")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build shared fixture: %v\n%s", err, output)
	}
	t.Run("Run", func(t *testing.T) {
		result, err := processrunner.Run(t.Context(), processrunner.Invocation{
			Binary: binary, Args: []string{"-mode", "output"}, RequireCompleteOutput: true,
		}, processrunner.RunOptions{})
		if err != nil || result.State != processrunner.StateSuccess || string(result.Output) != fixtureMessage {
			t.Fatalf("result=%+v output=%q error=%v", result, result.Output, err)
		}
	})
	t.Run("Start with policy", func(t *testing.T) {
		invocation := processrunner.Invocation{Binary: binary, Args: []string{"-mode", "output"}, HideWindow: true}
		if runtime.GOOS == "windows" {
			invocation.Limits = processrunner.ResourceLimits{CPUPercent: 50, MemoryCommitBytes: 512 << 20}
		}
		handle, err := processrunner.Start(t.Context(), invocation, processrunner.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer stopAndConfirm(t, handle)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		result, err := handle.Wait(ctx)
		if err != nil || string(result.Output) != fixtureMessage || handle.CleanupError() != nil {
			t.Fatalf("output=%q error=%v cleanup=%v", result.Output, err, handle.CleanupError())
		}
		if _, err := handle.ResourceUsage(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("StartStdio", func(t *testing.T) {
		handle, streams, err := processrunner.StartStdio(t.Context(), processrunner.Invocation{
			Binary: binary, Args: []string{"-mode", "echo"}, HideWindow: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stopAndConfirm(t, handle)
		const frame = "Content-Length: 2\r\n\r\n{}"
		if _, err := io.WriteString(streams.Stdin, frame); err != nil {
			t.Fatal(err)
		}
		body := make([]byte, len(frame))
		read := make(chan error, 1)
		go func() {
			_, err := io.ReadFull(streams.Stdout, body)
			read <- err
		}()
		select {
		case err := <-read:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			handle.Stop()
			t.Fatal("protocol read timed out; cleanup will join the Handle and close its pipes")
		}
		if string(body) != frame {
			t.Fatalf("protocol=%q, want %q", body, frame)
		}
		if err := streams.Stdin.Close(); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := handle.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

// stopAndConfirm joins the owned process and reports cleanup separately from cancellation.
func stopAndConfirm(t *testing.T, handle *processrunner.Handle) {
	t.Helper()
	handle.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := handle.Wait(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Errorf("wait: %v", err)
	}
	if ctx.Err() != nil || handle.CleanupError() != nil {
		t.Errorf("cleanup not confirmed: wait=%v cleanup=%v", ctx.Err(), handle.CleanupError())
	}
}
