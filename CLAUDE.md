# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

gh-pr-reviews is a GitHub CLI (`gh`) extension that identifies unresolved review comments in a pull request. It uses the Copilot SDK to classify comments (suggestion, nitpick, issue, question, approval, informational) and determine resolution status. Installed/run as `gh pr-reviews`.

## Common Commands

- **Build:** `go build -o gh-pr-reviews .`
- **Test:** `make test` (runs `go test ./... -coverprofile=coverage.out -covermode=count -count=1`)
- **Single test:** `go test ./path/to/pkg -run TestName`
- **Lint:** `make lint` (runs `golangci-lint run ./...`)
- **CI locally:** `make ci` (installs dev deps + runs tests)

## Architecture

The data flow is: CLI argument → `gh pr view` (PR identification) → GraphQL API (fetch reviews) → Copilot SDK (classify comments) → colored Markdown output to stdout (or JSON with `--json`).

- `main.go` — Entry point, delegates to `cmd.Execute()`
- `cmd/root.go` — Cobra root command. Resolves PR context by shelling out to `gh pr view`, orchestrates the full pipeline with spinner progress. Flags: `-R`, `-a`, `--json`, `-w`/`--width`, `--copilot-model`, `--verbose`
- `output/markdown.go` — Colored Markdown-style terminal output using `termenv`. Groups threads by file path, renders PR comments separately. Colors follow GitHub Copilot brand palette and auto-degrade based on terminal capability (`NO_COLOR`, non-TTY)
- `gh/gh.go` — GitHub GraphQL client using `go-github-client` factory for auth and `shurcooL/githubv4` for queries. Fetches `reviewThreads` (inline, with `databaseId` for REST API compatibility), `comments` (PR-level), and `reviews` (review summary bodies, skipping empty ones) with cursor-based pagination
- `review/review.go` — Core data types (`Thread`, `Comment`, `Data`, `ReplyComment`, `UnresolvedComment`), `CommentClassifier` interface, and `Analyze` function that builds classifier input, calls the classifier, and filters results based on resolution status. Output has four types: `thread` (with `thread_id`), `comment`, `review` (non-Copilot review summary bodies), and `suppressed`. `comment_id` is the REST API numeric ID (the review ID for `review`, `0` for `suppressed`). Threads include `replies` (follow-up comments after the first)
- `review/suppressed.go` — Parses the `Suppressed comments` section (one entry per `**path:line**` header plus its bullet text and fenced snippet) and the v2 overview's `Previously missed` section (one nested `<details>` per entry with a `` `path:line` `` line) out of Copilot review bodies (`SubmittedReview` → `SuppressedComment`)
- `review/copilot.go` — `CopilotClassifier` implementation using the Copilot SDK. Sends all PR comments as structured JSON in a single request, receives classification+resolution results. Includes copilot CLI version check (>= 1.0.128 required)
- `version/version.go` — Version constant for tagpr

### Key Design Decisions

- **CommentClassifier interface** in `review/review.go` enables testing with mock classifiers without requiring Copilot
- **GitHub-resolved threads always win**: if `isResolved` is true on GitHub, the thread is treated as resolved regardless of Copilot's classification
- **Category normalization**: unrecognized categories default to `informational`. `approval` and `informational` are always forced to resolved regardless of classifier output
- **Suppressed comments are Copilot-only and latest-review-only**: the parser is gated on the `copilot-pull-request-reviewer` login. Copilot re-emits every still-relevant finding on each re-review, so entries found only in older reviews are forced resolved (reason: superseded) and excluded from the classifier payload. `Previously missed` entries are not re-emitted, so all reviews' entries stay active and only exact `path:line` duplicates in older reviews are forced resolved
- **Single Copilot call**: all comments are sent as one structured JSON payload to minimize API calls
- PR identification delegates to `gh pr view` (supports PR number, URL, or current branch)

## Testing

Tests use table-driven patterns with a `mockClassifier` that implements `CommentClassifier`, so tests run without Copilot. Key test files:
- `review/review_test.go` — Analyze logic, resolution filtering, normalization
- `review/suppressed_test.go` — Suppressed comment parsing against a real-world Copilot review body fixture, author gating, outdated marking
- `review/copilot_test.go` — Copilot response parsing, version comparison
- `output/markdown_test.go` — Markdown rendering, word wrapping

## Developing from Source

```bash
go build .
gh extension remove pr-reviews    # if previously installed
gh extension install .
```

## Linting Rules

golangci-lint with these enabled linters: errorlint, godot, gosec, misspell (US locale), revive, funcorder. See `.golangci.yml` for details.

## Prerequisites

- GitHub Copilot CLI >= 1.0.128 must be installed (`copilot --version` to check, `copilot update` to upgrade)

## Release Process

Uses [tagpr](https://github.com/Songmu/tagpr) for automated releases. Version is managed in `version/version.go`. Tags use `v` prefix. Release binaries are built via `gh-extension-precompile`.
