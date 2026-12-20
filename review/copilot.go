package review

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	copilot "github.com/microsoft/copilot-sdk/go/v2"
)

// How often classifyChunk checks that the CLI process is still alive.
const (
	livenessInterval = 5 * time.Second
	livenessTimeout  = 15 * time.Second
)

const minCopilotVersion = "1.0.128"

// Keep enough room for the system prompt and the model's response. The SDK
// prompt limit is model-dependent, so use a conservative serialized-input
// limit and split larger requests into multiple calls.
const maxClassifyInputBytes = 100 * 1024

// errEntryTooLarge reports a single entry that cannot fit in any request.
var errEntryTooLarge = errors.New("a single review comment exceeds the classify input size limit")

const systemPrompt = `You are a code review comment classifier. You analyze PR review comments and classify each one.

IMPORTANT: Each thread contains a "comments" array listing the full conversation in chronological order. The first comment is the original review comment; subsequent comments are replies. You MUST read ALL comments in every thread before classifying. The conversation flow is critical for determining resolution status.

For each comment or thread, determine:
1. **category**: You MUST always choose exactly one of: "suggestion", "nitpick", "issue", "question", "approval", "informational". Never return any other value.
   - suggestion: Code change proposals or improvement requests ("you should fix this", "this pattern would be better")
   - nitpick: Minor style/formatting/naming issues (not blockers but suggest changes)
   - issue: Bug reports or problem identification ("this will break when...")
   - question: Questions about the code ("why did you do this?")
   - approval: Approval comments ("LGTM", "looks good")
   - informational: FYI, context, or background information. If a comment does not clearly fit into "suggestion", "nitpick", "issue", or "question", classify it as "informational"

2. **is_resolved**: Whether the feedback has been addressed. Only evaluate resolution for "suggestion", "nitpick", "issue", and "question" categories. For "approval" and "informational", always set is_resolved to true.
   - For threads with multiple comments, you MUST analyze the ENTIRE conversation to determine resolution:
     - For "suggestion", "nitpick", and "issue": A reply from the PR author acknowledging the feedback (e.g., "fixed", "done", "updated", explaining the change, or providing a valid justification for the current approach) indicates resolution.
     - For "question": Any substantive reply that answers the question indicates resolution. This includes explanations, clarifications, or references to relevant context. A question that has received a meaningful answer MUST be marked as resolved.
   - Only set is_resolved to false when there is NO meaningful reply addressing the concern, or when there is an ongoing unresolved disagreement after the latest reply.

3. **reason**: Brief explanation of your classification and resolution decision. When a thread has multiple comments, reference the relevant reply that influenced your decision.

You will receive a JSON object with "threads" (inline review threads), "pr_comments" (top-level PR comments), "suppressed_comments" (findings the reviewer listed in its review summary instead of posting inline), and "reviews" (summary bodies of submitted reviews).

Entries in "suppressed_comments" have no thread, so there are no replies to read. Classify them from the comment body and the attached "snippet" (when present) alone, and set is_resolved to false unless the body itself makes clear the concern no longer applies.

Entries in "reviews" have no thread. Each one carries its own "replies" (PR-level comments that link to that review) and "inline_threads" (inline threads submitted with that review, with their GitHub state). Judge resolution only from those two fields of the same entry, never from "pr_comments". A review with no replies and no inline threads is unresolved, unless it is an approval or informational. A body that only points at its inline comments ("see inline") is not informational: give it the category of that inline feedback, since an informational review is always reported as resolved. Such a body is resolved once all of its inline_threads have is_resolved true, and unresolved while any has is_resolved false. Always return every review under "reviews", never under "pr_comments".

Return a JSON object (no markdown fences) with the same structure, adding category, is_resolved, and reason fields:
{
  "threads": [{"thread_id": "...", "category": "...", "is_resolved": true/false, "reason": "..."}],
  "pr_comments": [{"id": "...", "category": "...", "is_resolved": true/false, "reason": "..."}],
  "suppressed_comments": [{"id": "...", "category": "...", "is_resolved": true/false, "reason": "..."}],
  "reviews": [{"id": "...", "category": "...", "is_resolved": true/false, "reason": "..."}]
}

Return ONLY valid JSON. Do not wrap in markdown code fences.`

// CopilotClassifier uses the Copilot SDK to classify review comments.
type CopilotClassifier struct {
	client  *copilot.Client
	session *copilot.Session
}

// newCopilotClient builds the client with the options both entry points share.
func newCopilotClient(cliPath string) *copilot.Client {
	return copilot.NewClient(&copilot.ClientOptions{
		// ModeEmpty would drop built-in tools, but it requires a BaseDirectory
		// or SessionFS for session state. ModeCodingAgent keeps the v1 behavior.
		// NewClient panics when Mode is unset.
		Mode:          copilot.ModeCodingAgent,
		Runtime:       copilot.SpawnedStdioConnection{Path: cliPath},
		Observability: copilot.ClientObservabilityOptions{LogLevel: "error"},
	})
}

// NewCopilotClassifier creates a new CopilotClassifier.
func NewCopilotClassifier(ctx context.Context, model string) (*CopilotClassifier, error) {
	cliPath, err := checkCopilotCLI()
	if err != nil {
		return nil, err
	}

	client := newCopilotClient(cliPath)

	if err := client.Start(ctx); err != nil {
		return nil, fmt.Errorf("failed to start copilot client: %w", err)
	}

	session, err := client.CreateSession(ctx, &copilot.CreateSessionOptions{
		Model:       model,
		Permissions: copilot.SessionPermissionOptions{OnRequest: copilot.PermissionHandler.ApproveAll},
		SystemMessage: &copilot.SystemMessageConfig{
			Content: systemPrompt,
		},
	})
	if err != nil {
		client.Stop() //nolint:errcheck
		return nil, fmt.Errorf("failed to create copilot session: %w", err)
	}

	return &CopilotClassifier{
		client:  client,
		session: session,
	}, nil
}

// ClassifyAll sends all review data to Copilot and returns classification results.
func (c *CopilotClassifier) ClassifyAll(ctx context.Context, input *ClassifyInput) (*ClassifyOutput, error) {
	chunks, err := splitClassifyInput(input, maxClassifyInputBytes)
	if err != nil {
		return nil, err
	}

	merged := &ClassifyOutput{}
	for _, chunk := range chunks {
		output, err := c.classifyChunk(ctx, chunk)
		if err != nil {
			return nil, err
		}
		merged.Threads = append(merged.Threads, output.Threads...)
		merged.PRComments = append(merged.PRComments, output.PRComments...)
		merged.Suppressed = append(merged.Suppressed, output.Suppressed...)
		merged.Reviews = append(merged.Reviews, output.Reviews...)
	}

	return merged, nil
}

// splitClassifyInput groups complete entries into requests below maxBytes.
// A thread is kept intact so the model always sees its complete conversation.
func splitClassifyInput(input *ClassifyInput, maxBytes int) ([]*ClassifyInput, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("classify input size limit must be positive")
	}

	chunks := make([]*ClassifyInput, 0, 1)
	current := &ClassifyInput{}

	flush := func() {
		if current.isEmpty() {
			return
		}
		chunks = append(chunks, current)
		current = &ClassifyInput{}
	}

	tryAdd := func(add func(*ClassifyInput)) error {
		candidate := cloneClassifyInput(current)
		add(candidate)
		encoded, err := json.Marshal(candidate)
		if err != nil {
			return fmt.Errorf("failed to marshal classify input chunk: %w", err)
		}
		if len(encoded) > maxBytes {
			if current.isEmpty() {
				return fmt.Errorf("%w of %d bytes", errEntryTooLarge, maxBytes)
			}
			flush()
			candidate = cloneClassifyInput(current)
			add(candidate)
			encoded, err = json.Marshal(candidate)
			if err != nil {
				return fmt.Errorf("failed to marshal classify input chunk: %w", err)
			}
			if len(encoded) > maxBytes {
				return fmt.Errorf("%w of %d bytes", errEntryTooLarge, maxBytes)
			}
		}
		*current = *candidate
		return nil
	}

	for _, thread := range input.Threads {
		thread := thread
		if err := tryAdd(func(chunk *ClassifyInput) { chunk.Threads = append(chunk.Threads, thread) }); err != nil {
			return nil, err
		}
	}
	for _, comment := range input.PRComments {
		comment := comment
		if err := tryAdd(func(chunk *ClassifyInput) { chunk.PRComments = append(chunk.PRComments, comment) }); err != nil {
			return nil, err
		}
	}
	// Replies to a review travel inside the review entry, so the order here
	// does not decide which request answers it.
	for _, r := range input.Reviews {
		r := r
		err := tryAdd(func(chunk *ClassifyInput) { chunk.Reviews = append(chunk.Reviews, r) })
		// A review with many linked replies is indivisible. Leaving it out lets
		// buildResults keep it listed as unclassified, whereas failing here would
		// discard the results of every other entry.
		if errors.Is(err, errEntryTooLarge) {
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	for _, comment := range input.Suppressed {
		comment := comment
		if err := tryAdd(func(chunk *ClassifyInput) { chunk.Suppressed = append(chunk.Suppressed, comment) }); err != nil {
			return nil, err
		}
	}
	flush()

	return chunks, nil
}

func cloneClassifyInput(input *ClassifyInput) *ClassifyInput {
	return &ClassifyInput{
		Threads:    append([]ClassifyInputThread(nil), input.Threads...),
		PRComments: append([]ClassifyInputPRComment(nil), input.PRComments...),
		Suppressed: append([]ClassifyInputSuppressed(nil), input.Suppressed...),
		Reviews:    append([]ClassifyInputReview(nil), input.Reviews...),
	}
}

// Close shuts down the Copilot session and client.
func (c *CopilotClassifier) Close() {
	if c.session != nil {
		c.session.Disconnect() //nolint:errcheck
	}
	if c.client != nil {
		c.client.Stop() //nolint:errcheck
	}
}

func (c *CopilotClassifier) classifyChunk(ctx context.Context, input *ClassifyInput) (*ClassifyOutput, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal classify input: %w", err)
	}

	var responseContent string
	done := make(chan struct{})
	var eventErr error

	unsubscribe := c.session.On(func(event copilot.SessionEvent) {
		switch event.Type() {
		case copilot.SessionEventTypeAssistantMessage:
			if d, ok := event.Data.(*copilot.AssistantMessageData); ok {
				responseContent = d.Content
			}
		case copilot.SessionEventTypeSessionIdle:
			close(done)
		case copilot.SessionEventTypeSessionError:
			if d, ok := event.Data.(*copilot.SessionErrorData); ok {
				eventErr = fmt.Errorf("copilot error: %s", d.Message)
			}
			select {
			case <-done:
			default:
				close(done)
			}
		}
	})
	defer unsubscribe()

	_, err = c.session.Send(ctx, copilot.MessageOptions{
		Prompt: string(inputJSON),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send message to copilot: %w", err)
	}

	// The SDK exposes no signal for the CLI process dying, so probe the session
	// while waiting. Client.Ping is no use here because it silently restarts a
	// dead CLI and succeeds, whereas session requests fail with the exit error.
	err = waitUntilDone(ctx, done, func(ctx context.Context) error {
		_, err := c.session.GetEvents(ctx)
		return err
	}, livenessInterval, livenessTimeout)
	if err != nil {
		if errors.Is(err, errLivenessProbe) {
			// Session.Disconnect, which the deferred Close calls first, uses an
			// unbounded context, so an unresponsive CLI would hang it. Stop the
			// client now to run its bounded shutdown before that.
			c.client.Stop() //nolint:errcheck
		}
		return nil, err
	}

	if eventErr != nil {
		return nil, eventErr
	}

	output, err := parseClassifyOutput(responseContent)
	if err != nil {
		return nil, fmt.Errorf("failed to parse copilot response: %w", err)
	}

	return output, nil
}

var errLivenessProbe = errors.New("copilot CLI is not responding")

// waitUntilDone blocks until done is closed or ctx ends. It calls probe every
// interval in its own goroutine, so a pending probe never hides completion,
// and fails with errLivenessProbe when a probe errors.
func waitUntilDone(ctx context.Context, done <-chan struct{}, probe func(context.Context) error, interval, timeout time.Duration) error {
	probeCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	failed := make(chan error, 1)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-probeCtx.Done():
				return
			case <-ticker.C:
				pc, cancelProbe := context.WithTimeout(probeCtx, timeout)
				err := probe(pc)
				cancelProbe()
				if err != nil && probeCtx.Err() == nil {
					failed <- err
					return
				}
			}
		}
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case err := <-failed:
		select {
		case <-done:
			// Completion wins over a probe that failed at the same moment.
			return nil
		default:
		}
		return fmt.Errorf("%w: %w", errLivenessProbe, err)
	}
}

// checkCopilotCLI resolves the copilot CLI to launch and verifies its version.
// The path is passed to the SDK explicitly because the SDK no longer falls back
// to "copilot" in PATH and would otherwise require a runtime embedded with
// cmd/bundler, which cannot be produced by the cross-compiling release build.
func checkCopilotCLI() (string, error) {
	cliPath := os.Getenv("COPILOT_CLI_PATH")
	if cliPath == "" {
		p, err := exec.LookPath("copilot")
		if err != nil {
			return "", fmt.Errorf("copilot CLI not found. Please install GitHub Copilot CLI >= %s", minCopilotVersion)
		}
		cliPath = p
	}

	name, args := copilotVersionCommand(cliPath)
	out, err := exec.Command(name, args...).Output() //nolint:gosec // cliPath comes from PATH lookup or the user's own COPILOT_CLI_PATH
	if err != nil {
		return "", fmt.Errorf("failed to run %s --version: %w", cliPath, err)
	}

	version := parseCopilotVersion(string(out))
	if version == "" {
		return "", fmt.Errorf("could not parse copilot CLI version from: %s", strings.TrimSpace(string(out)))
	}

	if compareVersions(version, minCopilotVersion) < 0 {
		return "", fmt.Errorf("copilot CLI version %s is too old. Please update to >= %s (run: copilot update)", version, minCopilotVersion)
	}

	return cliPath, nil
}

// copilotVersionCommand mirrors how the SDK launches cliPath, which runs a .js
// entry point through node instead of relying on a shebang that Windows ignores.
func copilotVersionCommand(cliPath string) (string, []string) {
	if strings.HasSuffix(cliPath, ".js") {
		return "node", []string{cliPath, "--version"}
	}
	return cliPath, []string{"--version"}
}

var versionRegexp = regexp.MustCompile(`(\d+\.\d+\.\d+)`)

func parseCopilotVersion(output string) string {
	m := versionRegexp.FindString(output)
	return m
}

// compareVersions compares two semver-like version strings (e.g., "0.0.411" vs "0.0.410").
// Returns -1, 0, or 1.
func compareVersions(a, b string) int {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	for i := range max(len(aParts), len(bParts)) {
		var av, bv int
		if i < len(aParts) {
			av, _ = strconv.Atoi(aParts[i])
		}
		if i < len(bParts) {
			bv, _ = strconv.Atoi(bParts[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

func parseClassifyOutput(raw string) (*ClassifyOutput, error) {
	raw = strings.TrimSpace(raw)
	// Defensively strip markdown code fences.
	if strings.HasPrefix(raw, "```") {
		lines := strings.SplitN(raw, "\n", 2)
		if len(lines) > 1 {
			raw = lines[1]
		}
		if idx := strings.LastIndex(raw, "```"); idx >= 0 {
			raw = raw[:idx]
		}
		raw = strings.TrimSpace(raw)
	}

	var output ClassifyOutput
	if err := json.Unmarshal([]byte(raw), &output); err != nil {
		return nil, fmt.Errorf("failed to unmarshal classify output: %w (raw: %s)", err, truncate(raw, 200))
	}
	return &output, nil
}

// ListCopilotModels returns available model IDs from the Copilot SDK.
func ListCopilotModels(ctx context.Context) ([]string, error) {
	cliPath, err := checkCopilotCLI()
	if err != nil {
		return nil, err
	}

	client := newCopilotClient(cliPath)

	if err := client.Start(ctx); err != nil {
		return nil, fmt.Errorf("failed to start copilot client: %w", err)
	}
	defer client.Stop() //nolint:errcheck

	models, err := client.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %w", err)
	}

	ids := make([]string, 0, len(models))
	for _, m := range models {
		ids = append(ids, m.ID)
	}
	return ids, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
