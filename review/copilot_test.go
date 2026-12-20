package review

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSplitClassifyInput(t *testing.T) {
	line := 10
	input := &ClassifyInput{
		Threads: []ClassifyInputThread{
			{ThreadID: "T1", Comments: []ClassifyInputComment{{Body: strings.Repeat("a", 40)}}},
			{ThreadID: "T2", Comments: []ClassifyInputComment{{Body: strings.Repeat("b", 40)}}},
		},
		PRComments: []ClassifyInputPRComment{{ID: "P1", Body: strings.Repeat("c", 40)}},
		Suppressed: []ClassifyInputSuppressed{{ID: "S1", Path: "file.go", Line: &line, Body: strings.Repeat("d", 40)}},
		Reviews:    []ClassifyInputReview{{ID: "R1", Body: strings.Repeat("e", 40)}},
	}

	chunks, err := splitClassifyInput(input, 250)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 2 {
		t.Fatalf("expected input to be split, got %d chunk(s)", len(chunks))
	}

	var threadIDs, commentIDs, suppressedIDs, reviewIDs []string
	for _, chunk := range chunks {
		encoded, err := json.Marshal(chunk)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > 250 {
			t.Errorf("chunk is %d bytes, want at most 250", len(encoded))
		}
		for _, thread := range chunk.Threads {
			threadIDs = append(threadIDs, thread.ThreadID)
		}
		for _, comment := range chunk.PRComments {
			commentIDs = append(commentIDs, comment.ID)
		}
		for _, comment := range chunk.Suppressed {
			suppressedIDs = append(suppressedIDs, comment.ID)
		}
		for _, r := range chunk.Reviews {
			reviewIDs = append(reviewIDs, r.ID)
		}
	}
	if got, want := strings.Join(threadIDs, ","), "T1,T2"; got != want {
		t.Errorf("thread IDs = %q, want %q", got, want)
	}
	if got, want := strings.Join(commentIDs, ","), "P1"; got != want {
		t.Errorf("comment IDs = %q, want %q", got, want)
	}
	if got, want := strings.Join(suppressedIDs, ","), "S1"; got != want {
		t.Errorf("suppressed IDs = %q, want %q", got, want)
	}
	if got, want := strings.Join(reviewIDs, ","), "R1"; got != want {
		t.Errorf("review IDs = %q, want %q", got, want)
	}
}

func TestSplitClassifyInputRejectsOversizedEntry(t *testing.T) {
	input := &ClassifyInput{
		Threads: []ClassifyInputThread{{
			ThreadID: "T1",
			Comments: []ClassifyInputComment{{Body: strings.Repeat("a", 100)}},
		}},
	}

	if _, err := splitClassifyInput(input, 50); err == nil {
		t.Fatal("expected oversized entry error")
	}
}

func TestParseClassifyOutput(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
		check   func(t *testing.T, o *ClassifyOutput)
	}{
		{
			name: "plain JSON",
			raw:  `{"threads":[{"thread_id":"T1","category":"suggestion","is_resolved":false,"reason":"not fixed"}],"pr_comments":[]}`,
			check: func(t *testing.T, o *ClassifyOutput) {
				t.Helper()
				if len(o.Threads) != 1 {
					t.Fatalf("expected 1 thread, got %d", len(o.Threads))
				}
				if o.Threads[0].Category != "suggestion" {
					t.Errorf("expected category suggestion, got %s", o.Threads[0].Category)
				}
				if o.Threads[0].IsResolved {
					t.Error("expected IsResolved to be false")
				}
			},
		},
		{
			name: "markdown fenced JSON",
			raw:  "```json\n{\"threads\":[],\"pr_comments\":[{\"id\":\"PC1\",\"category\":\"question\",\"is_resolved\":true,\"reason\":\"answered\"}]}\n```",
			check: func(t *testing.T, o *ClassifyOutput) {
				t.Helper()
				if len(o.PRComments) != 1 {
					t.Fatalf("expected 1 PR comment, got %d", len(o.PRComments))
				}
				if o.PRComments[0].Category != "question" {
					t.Errorf("expected category question, got %s", o.PRComments[0].Category)
				}
			},
		},
		{
			name: "markdown fenced without language",
			raw:  "```\n{\"threads\":[],\"pr_comments\":[]}\n```",
			check: func(t *testing.T, o *ClassifyOutput) {
				t.Helper()
				if len(o.Threads) != 0 {
					t.Errorf("expected 0 threads, got %d", len(o.Threads))
				}
			},
		},
		{
			name:    "invalid JSON",
			raw:     "not json at all",
			wantErr: true,
		},
		{
			name:    "empty string",
			raw:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := parseClassifyOutput(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.check != nil {
				tt.check(t, output)
			}
		})
	}
}

func TestParseCopilotVersion(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"GitHub Copilot CLI 1.0.50.\n", "1.0.50"},
		{"GitHub Copilot CLI 1.0.51.\nRun 'copilot update' to check for updates.\n", "1.0.51"},
		{"GitHub Copilot CLI 1.0.128.\nRun 'copilot update' to check for updates.\n", "1.0.128"},
		{"1.2.3", "1.2.3"},
		{"no version here", ""},
	}
	for _, tt := range tests {
		got := parseCopilotVersion(tt.input)
		if got != tt.want {
			t.Errorf("parseCopilotVersion(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"0.0.411", "0.0.411", 0},
		{"0.0.412", "0.0.411", 1},
		{"0.0.410", "0.0.411", -1},
		{"0.1.0", "0.0.999", 1},
		{"1.0.0", "0.99.99", 1},
		// The minimum must point at a CLI that speaks SDK protocol version 4.
		{"1.0.127", minCopilotVersion, -1},
		{"1.0.128", minCopilotVersion, 0},
		{"1.0.130", minCopilotVersion, 1},
	}
	for _, tt := range tests {
		got := compareVersions(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestCopilotVersionCommand(t *testing.T) {
	tests := []struct {
		cliPath  string
		wantName string
		wantArgs []string
	}{
		{"/opt/homebrew/bin/copilot", "/opt/homebrew/bin/copilot", []string{"--version"}},
		{"/path/to/runtime/index.js", "node", []string{"/path/to/runtime/index.js", "--version"}},
	}
	for _, tt := range tests {
		name, args := copilotVersionCommand(tt.cliPath)
		if name != tt.wantName || !slices.Equal(args, tt.wantArgs) {
			t.Errorf("copilotVersionCommand(%q) = %q %q, want %q %q", tt.cliPath, name, args, tt.wantName, tt.wantArgs)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("expected hello, got %s", got)
	}
	if got := truncate("hello world", 5); got != "hello..." {
		t.Errorf("expected hello..., got %s", got)
	}
}

func TestNewCopilotClient(t *testing.T) {
	// NewClient panics when ClientOptions.Mode is unset, and does not spawn
	// the CLI until Start, so this needs no Copilot CLI.
	if client := newCopilotClient("/nonexistent/copilot"); client == nil {
		t.Fatal("newCopilotClient returned nil")
	}
}

func TestWaitUntilDone(t *testing.T) {
	blockUntilCanceled := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}

	t.Run("completion during a pending probe wins", func(t *testing.T) {
		done := make(chan struct{})
		probing := make(chan struct{})
		go func() {
			<-probing
			close(done)
		}()
		probe := func(ctx context.Context) error {
			close(probing)
			return blockUntilCanceled(ctx)
		}
		if err := waitUntilDone(context.Background(), done, probe, time.Millisecond, time.Minute); err != nil {
			t.Fatalf("got %v, want nil", err)
		}
	})

	t.Run("probe timeout is reported when classification never completes", func(t *testing.T) {
		err := waitUntilDone(context.Background(), make(chan struct{}), blockUntilCanceled, time.Millisecond, 10*time.Millisecond)
		if !errors.Is(err, errLivenessProbe) {
			t.Fatalf("got %v, want errLivenessProbe", err)
		}
	})

	t.Run("probe error is reported", func(t *testing.T) {
		probe := func(context.Context) error { return errors.New("exited") }
		err := waitUntilDone(context.Background(), make(chan struct{}), probe, time.Millisecond, time.Minute)
		if !errors.Is(err, errLivenessProbe) {
			t.Fatalf("got %v, want errLivenessProbe", err)
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := waitUntilDone(ctx, make(chan struct{}), func(context.Context) error { return nil }, time.Hour, time.Minute)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	})
}

func TestSplitClassifyInputSkipsOversizedReview(t *testing.T) {
	input := &ClassifyInput{
		PRComments: []ClassifyInputPRComment{{ID: "P1", Body: "small"}},
		Reviews: []ClassifyInputReview{
			{ID: "R_big", Replies: []ClassifyInputComment{{Body: strings.Repeat("x", 500)}}},
			{ID: "R_ok", Body: "ok"},
		},
	}
	chunks, err := splitClassifyInput(input, 300)
	if err != nil {
		t.Fatalf("an oversized review must not fail the whole request: %v", err)
	}
	var ids []string
	for _, c := range chunks {
		for _, r := range c.Reviews {
			ids = append(ids, r.ID)
		}
	}
	if strings.Join(ids, ",") != "R_ok" {
		t.Errorf("review IDs = %v, want only R_ok", ids)
	}
}
