package review

import (
	"context"
	"fmt"
	"time"
)

// Comment represents a single review comment.
type Comment struct {
	ID         string    `json:"id"`
	DatabaseID int64     `json:"database_id"`
	Body       string    `json:"body"`
	Author     string    `json:"author"`
	CreatedAt  time.Time `json:"created_at"`
	URL        string    `json:"url"`
	DiffHunk   string    `json:"diff_hunk,omitempty"`
	CommitID   string    `json:"commit_id,omitempty"`
}

// Thread represents an inline review thread.
type Thread struct {
	ID         string    `json:"id"`
	IsResolved bool      `json:"is_resolved"`
	IsOutdated bool      `json:"is_outdated"`
	Path       string    `json:"path"`
	Line       *int      `json:"line,omitempty"`
	Comments   []Comment `json:"comments"`
}

// Data holds all review data for a PR.
type Data struct {
	Threads    []Thread          `json:"threads"`
	PRComments []Comment         `json:"pr_comments"`
	Reviews    []SubmittedReview `json:"reviews"`
}

// ClassifyInputThread is a thread entry sent to the classifier.
type ClassifyInputThread struct {
	ThreadID string                 `json:"thread_id"`
	Type     string                 `json:"type"`
	Path     string                 `json:"path,omitempty"`
	Line     *int                   `json:"line,omitempty"`
	Comments []ClassifyInputComment `json:"comments"`
}

// ClassifyInputComment is a comment entry sent to the classifier.
type ClassifyInputComment struct {
	Author    string `json:"author"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

// ClassifyInputPRComment is a PR-level comment entry sent to the classifier.
type ClassifyInputPRComment struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

// ClassifyInputSuppressed is a Copilot suppressed comment entry sent to the classifier.
type ClassifyInputSuppressed struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Line      *int   `json:"line,omitempty"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	Snippet   string `json:"snippet,omitempty"`
	CreatedAt string `json:"created_at"`
}

// ClassifyInput is the full input sent to the classifier.
type ClassifyInput struct {
	Threads    []ClassifyInputThread     `json:"threads"`
	PRComments []ClassifyInputPRComment  `json:"pr_comments"`
	Suppressed []ClassifyInputSuppressed `json:"suppressed_comments"`
	Reviews    []ClassifyInputPRComment  `json:"reviews"`
}

func (in *ClassifyInput) isEmpty() bool {
	return len(in.Threads) == 0 && len(in.PRComments) == 0 && len(in.Suppressed) == 0 && len(in.Reviews) == 0
}

// ClassifyOutputThread is a classified thread result.
type ClassifyOutputThread struct {
	ThreadID   string `json:"thread_id"`
	Category   string `json:"category"`
	IsResolved bool   `json:"is_resolved"`
	Reason     string `json:"reason"`
}

// ClassifyOutputPRComment is a classified PR comment result.
type ClassifyOutputPRComment struct {
	ID         string `json:"id"`
	Category   string `json:"category"`
	IsResolved bool   `json:"is_resolved"`
	Reason     string `json:"reason"`
}

// ClassifyOutputSuppressed is a classified suppressed comment result.
type ClassifyOutputSuppressed struct {
	ID         string `json:"id"`
	Category   string `json:"category"`
	IsResolved bool   `json:"is_resolved"`
	Reason     string `json:"reason"`
}

// ClassifyOutput is the full output from the classifier.
type ClassifyOutput struct {
	Threads    []ClassifyOutputThread     `json:"threads"`
	PRComments []ClassifyOutputPRComment  `json:"pr_comments"`
	Suppressed []ClassifyOutputSuppressed `json:"suppressed_comments"`
	Reviews    []ClassifyOutputPRComment  `json:"reviews"`
}

// CommentClassifier classifies review comments.
type CommentClassifier interface {
	ClassifyAll(ctx context.Context, input *ClassifyInput) (*ClassifyOutput, error)
	Close()
}

// ReplyComment represents a follow-up comment in a thread.
type ReplyComment struct {
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	URL       string    `json:"url"`
}

// UnresolvedComment is the JSON output structure for CLI results.
type UnresolvedComment struct {
	ThreadID  string         `json:"thread_id,omitempty"`
	CommentID int64          `json:"comment_id"`
	Type      string         `json:"type"`
	Path      string         `json:"path,omitempty"`
	Line      *int           `json:"line,omitempty"`
	CommitID  string         `json:"commit_id,omitempty"`
	DiffHunk  string         `json:"diff_hunk,omitempty"`
	Author    string         `json:"author"`
	Body      string         `json:"body"`
	URL       string         `json:"url"`
	Category  string         `json:"category"`
	Resolved  bool           `json:"resolved"`
	Reason    string         `json:"reason"`
	Replies   []ReplyComment `json:"replies,omitempty"`
}

// Analyze classifies and filters review comments, returning unresolved ones (or all if showAll is true).
func Analyze(ctx context.Context, data *Data, classifier CommentClassifier, showAll bool) ([]UnresolvedComment, error) {
	suppressed := ExtractSuppressedComments(data.Reviews)

	input := buildClassifyInput(data, suppressed)
	if len(data.Threads) == 0 && len(data.PRComments) == 0 && len(suppressed) == 0 && len(input.Reviews) == 0 {
		return []UnresolvedComment{}, nil
	}

	output, err := classifier.ClassifyAll(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to classify comments: %w", err)
	}

	return buildResults(data, suppressed, output, showAll), nil
}

func buildClassifyInput(data *Data, suppressed []SuppressedComment) *ClassifyInput {
	input := &ClassifyInput{}

	for _, t := range data.Threads {
		// Threads resolved on GitHub are forced resolved below, so classifying
		// them would only inflate the single Copilot request.
		if t.IsResolved {
			continue
		}
		ct := ClassifyInputThread{
			ThreadID: t.ID,
			Type:     "inline",
			Path:     t.Path,
			Line:     t.Line,
		}
		for _, c := range t.Comments {
			ct.Comments = append(ct.Comments, ClassifyInputComment{
				Author:    c.Author,
				Body:      c.Body,
				CreatedAt: c.CreatedAt.Format(time.RFC3339),
			})
		}
		input.Threads = append(input.Threads, ct)
	}

	for _, c := range data.PRComments {
		input.PRComments = append(input.PRComments, ClassifyInputPRComment{
			ID:        c.ID,
			Author:    c.Author,
			Body:      c.Body,
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
		})
	}

	for _, r := range humanReviews(data.Reviews) {
		input.Reviews = append(input.Reviews, ClassifyInputPRComment{
			ID:        r.ID,
			Author:    r.Author,
			Body:      r.Body,
			CreatedAt: r.SubmittedAt.Format(time.RFC3339),
		})
	}

	for _, s := range suppressed {
		// Outdated entries are forced resolved below, so classifying them would
		// only inflate the single Copilot request.
		if s.IsOutdated {
			continue
		}
		input.Suppressed = append(input.Suppressed, ClassifyInputSuppressed{
			ID:        s.ID,
			Path:      s.Path,
			Line:      s.Line,
			Author:    s.Author,
			Body:      s.Body,
			Snippet:   s.Snippet,
			CreatedAt: s.CreatedAt.Format(time.RFC3339),
		})
	}

	return input
}

// humanReviews returns the reviews whose summary body is feedback in its own
// right. Copilot's summary is an overview of the inline comments it posted,
// and its only actionable parts are parsed out as suppressed comments.
func humanReviews(reviews []SubmittedReview) []SubmittedReview {
	var out []SubmittedReview
	for _, r := range reviews {
		if isCopilotReviewer(r.Author) {
			continue
		}
		out = append(out, r)
	}
	return out
}

const defaultCategory = "informational"

// normalizeCategory falls back to "informational" for unrecognized categories.
func normalizeCategory(category string) string {
	switch category {
	case "suggestion", "nitpick", "issue", "question", "approval", "informational":
		return category
	default:
		return defaultCategory
	}
}

// normalizeResolved forces is_resolved to true for categories that are always resolved.
func normalizeResolved(category string, resolved bool) bool {
	switch category {
	case "approval", "informational":
		return true
	default:
		return resolved
	}
}

// supersededReason explains why a suppressed comment from an older Copilot
// review is reported as resolved.
const supersededReason = "not listed in the latest Copilot review, so it is superseded"

// reportedAgainReason explains why a "Previously missed" entry is reported as
// resolved when a later Copilot review lists the same path and line again.
const reportedAgainReason = "reported again at the same location in a later Copilot review"

// resolvedOnGitHubReason explains why a thread resolved on GitHub is reported
// as resolved without a classification.
const resolvedOnGitHubReason = "marked as resolved on GitHub"

// unclassifiedReason explains why a suppressed comment the classifier did not
// return a result for is reported as unresolved.
const unclassifiedReason = "the classifier returned no result for this comment, so it is reported as unresolved"

func buildResults(data *Data, suppressed []SuppressedComment, output *ClassifyOutput, showAll bool) []UnresolvedComment {
	results := []UnresolvedComment{}

	threadMap := make(map[string]*ClassifyOutputThread, len(output.Threads))
	for i := range output.Threads {
		threadMap[output.Threads[i].ThreadID] = &output.Threads[i]
	}

	for _, t := range data.Threads {
		resolved := t.IsResolved
		category := defaultCategory
		reason := ""
		switch classified, ok := threadMap[t.ID]; {
		case t.IsResolved:
			reason = resolvedOnGitHubReason
		case ok:
			category = normalizeCategory(classified.Category)
			reason = classified.Reason
			resolved = normalizeResolved(category, classified.IsResolved)
		default:
			resolved = normalizeResolved(category, false)
		}

		if !showAll && resolved {
			continue
		}

		// Use the first comment as the representative.
		var author, body, url, commitID, diffHunk string
		var commentID int64
		if len(t.Comments) > 0 {
			author = t.Comments[0].Author
			body = t.Comments[0].Body
			url = t.Comments[0].URL
			commentID = t.Comments[0].DatabaseID
			commitID = t.Comments[0].CommitID
			diffHunk = t.Comments[0].DiffHunk
		}

		// Collect replies (all comments after the first).
		var replies []ReplyComment
		if len(t.Comments) > 1 {
			for _, rc := range t.Comments[1:] {
				replies = append(replies, ReplyComment{
					Author:    rc.Author,
					Body:      rc.Body,
					CreatedAt: rc.CreatedAt,
					URL:       rc.URL,
				})
			}
		}

		results = append(results, UnresolvedComment{
			ThreadID:  t.ID,
			CommentID: commentID,
			Type:      "thread",
			Path:      t.Path,
			Line:      t.Line,
			CommitID:  commitID,
			DiffHunk:  diffHunk,
			Author:    author,
			Body:      body,
			URL:       url,
			Category:  category,
			Resolved:  resolved,
			Reason:    reason,
			Replies:   replies,
		})
	}

	suppressedMap := make(map[string]*ClassifyOutputSuppressed, len(output.Suppressed))
	for i := range output.Suppressed {
		suppressedMap[output.Suppressed[i].ID] = &output.Suppressed[i]
	}

	for _, s := range suppressed {
		category := defaultCategory
		reason := ""
		resolved := false
		switch classified, ok := suppressedMap[s.ID]; {
		case s.IsOutdated:
			resolved = true
			reason = s.OutdatedReason
		case ok:
			category = normalizeCategory(classified.Category)
			reason = classified.Reason
			resolved = normalizeResolved(category, classified.IsResolved)
		default:
			// Threads and PR comments fall back to resolved here, but a suppressed
			// comment has no GitHub-side resolution state to cross-check against.
			// Hiding it on a missing classification would discard the only copy of
			// a finding that exists nowhere else in the API.
			reason = unclassifiedReason
		}

		if !showAll && resolved {
			continue
		}

		results = append(results, UnresolvedComment{
			Type:     "suppressed",
			Path:     s.Path,
			Line:     s.Line,
			DiffHunk: s.Snippet,
			Author:   s.Author,
			Body:     s.Body,
			URL:      s.URL,
			Category: category,
			Resolved: resolved,
			Reason:   reason,
		})
	}

	reviews := humanReviews(data.Reviews)
	topLevel := make([]Comment, 0, len(reviews))
	for _, r := range reviews {
		topLevel = append(topLevel, Comment{
			ID:         r.ID,
			DatabaseID: r.DatabaseID,
			Body:       r.Body,
			Author:     r.Author,
			URL:        r.URL,
		})
	}
	results = appendTopLevel(results, "review", topLevel, output.Reviews, showAll)
	results = appendTopLevel(results, "comment", data.PRComments, output.PRComments, showAll)

	return results
}

// appendTopLevel appends results for comments that sit on the PR as a whole
// rather than in a thread, such as review summary bodies and PR-level comments.
func appendTopLevel(results []UnresolvedComment, typ string, comments []Comment, classified []ClassifyOutputPRComment, showAll bool) []UnresolvedComment {
	classifiedMap := make(map[string]*ClassifyOutputPRComment, len(classified))
	for i := range classified {
		classifiedMap[classified[i].ID] = &classified[i]
	}

	for _, c := range comments {
		cl, ok := classifiedMap[c.ID]
		resolved := false
		category := defaultCategory
		reason := ""
		if ok {
			category = normalizeCategory(cl.Category)
			reason = cl.Reason
			resolved = cl.IsResolved
		}
		resolved = normalizeResolved(category, resolved)

		if !showAll && resolved {
			continue
		}

		results = append(results, UnresolvedComment{
			CommentID: c.DatabaseID,
			Type:      typ,
			Author:    c.Author,
			Body:      c.Body,
			URL:       c.URL,
			Category:  category,
			Resolved:  resolved,
			Reason:    reason,
		})
	}
	return results
}
