# Changelog

## [v0.16.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.16.0...v0.16.1) - 2026-12-20

### Fix bug 🐛
- fix: list non-Copilot review summary bodies as review entries by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/108
### Dependency Updates ⬆️
- chore(deps): bump golang.org/x/term from 0.47.0 to 0.49.0 in the dependencies group across 1 directory by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/106

## [v0.16.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.15.2...v0.16.0) - 2026-12-17

### Breaking Changes 🛠
- fix: migrate to Copilot SDK v2 for protocol version 4 by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/105
### Dependency Updates ⬆️
- chore(deps): bump go.opentelemetry.io/otel/trace from 1.35.0 to 1.47.0 by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/99
- chore(deps): bump github.com/klauspost/compress from 1.18.7 to 1.20.2 by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/103
- chore(deps): bump the dependencies group across 1 directory with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/102

## [v0.15.2](https://github.com/k1LoW/gh-pr-reviews/compare/v0.15.1...v0.15.2) - 2026-11-05

### Dependency Updates ⬆️
- chore(deps): bump github.com/klauspost/compress from 1.18.3 to 1.18.7 by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/95
- chore(deps): bump the dependencies group with 3 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/94
- chore(deps): bump Songmu/tagpr from 1.21.1 to 1.21.2 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/93

## [v0.15.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.15.0...v0.15.1) - 2026-10-08

### Fix bug 🐛
- fix: launch the copilot CLI found in PATH explicitly by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/91

## [v0.15.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.14.1...v0.15.0) - 2026-10-08

### New Features 🎉
- feat: report Copilot "Previously missed" findings as suppressed comments by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/89
### Dependency Updates ⬆️
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/88
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/87

## [v0.14.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.14.0...v0.14.1) - 2026-09-30

### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.11 to 1.0.13 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/80
- chore(deps): bump Songmu/tagpr from 1.20.2 to 1.20.3 in the dependencies group across 1 directory by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/81
- chore(deps): bump golang.org/x/term from 0.45.0 to 0.46.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/83
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.13 to 1.0.14 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/84
- chore(deps): bump Songmu/tagpr from 1.20.3 to 1.21.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/86
### Other Changes
- ci: generate CREDITS with gocredits v1.0.0 from a make target by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/85

## [v0.14.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.13.0...v0.14.0) - 2026-09-02

### Breaking Changes 🛠
- fix: exclude GitHub-resolved threads from the classifier input by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/78
### Dependency Updates ⬆️
- chore(deps): bump github.com/k1LoW/go-github-client/v79 from 79.0.22 to 79.0.23 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/77
- chore(deps): bump Songmu/tagpr from 1.20.1 to 1.20.2 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/76

## [v0.13.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.12.1...v0.13.0) - 2026-08-26

### New Features 🎉
- fix: split large classifier inputs by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/74
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.9 to 1.0.11 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/73

## [v0.12.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.12.0...v0.12.1) - 2026-08-17

### Fix bug 🐛
- fix: paginate comments within a review thread by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/71
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.6 to 1.0.9 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/70

## [v0.12.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.11.2...v0.12.0) - 2026-08-05

### New Features 🎉
- feat: report Copilot suppressed comments as individual review targets by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/68
### Dependency Updates ⬆️
- chore(deps): bump the dependencies group across 1 directory with 4 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/67
- chore(deps): bump the dependencies group across 1 directory with 3 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/65

## [v0.11.2](https://github.com/k1LoW/gh-pr-reviews/compare/v0.11.1...v0.11.2) - 2026-06-30

### Dependency Updates ⬆️
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/59
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.1 to 1.0.2 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/58
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.2 to 1.0.4 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/62
- chore(deps): bump actions/setup-go from 6.4.0 to 6.5.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/61

## [v0.11.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.11.0...v0.11.1) - 2026-06-17

### Dependency Updates ⬆️
- chore(deps): bump golang.org/x/term from 0.43.0 to 0.44.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/55
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.0 to 1.0.1 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/57

## [v0.11.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.10.2...v0.11.0) - 2026-06-04

### New Features 🎉
- fix: support Copilot CLI v1.0.51 by @lemonadern in https://github.com/k1LoW/gh-pr-reviews/pull/52
### Dependency Updates ⬆️
- chore(deps): bump the dependencies group across 1 directory with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/47
- chore(deps): bump github.com/github/copilot-sdk/go from 0.2.2 to 0.3.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/48
- chore(deps): bump golang.org/x/term from 0.42.0 to 0.43.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/51
- chore(deps): bump Songmu/tagpr from 1.18.3 to 1.19.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/50
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/53
- chore(deps): bump the dependencies group across 1 directory with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/54

## [v0.10.2](https://github.com/k1LoW/gh-pr-reviews/compare/v0.10.1...v0.10.2) - 2026-04-20
### Other Changes
- Include link to original comment in PR-level reply drafts by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/44

## [v0.10.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.10.0...v0.10.1) - 2026-04-15
### Dependency Updates ⬆️
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/42

## [v0.10.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.9.0...v0.10.0) - 2026-04-09
### Breaking Changes 🛠
- fix: improve thread conversation analysis for resolution detection by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/40
### Dependency Updates ⬆️
- chore(deps): bump Songmu/tagpr from 1.17.1 to 1.18.1 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/38
- chore(deps): bump github.com/github/copilot-sdk/go from 0.2.0 to 0.2.1 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/37

## [v0.9.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.8.0...v0.9.0) - 2026-04-07
### Breaking Changes 🛠
- fix: return empty JSON array instead of null when no unresolved comments by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/36
### Fix bug 🐛
- fix: always apply normalizeResolved for informational and approval categories by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/34

## [v0.8.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.7.0...v0.8.0) - 2026-04-05
### New Features 🎉
- feat: make triage-pr-reviews skill interactive with one-by-one walkthrough by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/33
### Dependency Updates ⬆️
- chore(deps): bump reviewdog/action-golangci-lint from 2.8.0 to 2.10.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/29
- chore(deps): bump golang.org/x/term from 0.40.0 to 0.41.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/28
- chore(deps): bump github.com/github/copilot-sdk/go from 0.1.32 to 0.2.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/31
- chore(deps): bump actions/setup-go from 6.3.0 to 6.4.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/32

## [v0.7.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.6.0...v0.7.0) - 2026-03-13
### Breaking Changes 🛠
- refactor: replace validCategories map with switch and extract default constant by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/26

## [v0.6.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.5.2...v0.6.0) - 2026-03-12
### Breaking Changes 🛠
- fix: normalize Copilot classification output by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/25
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 0.1.30 to 0.1.32 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/23

## [v0.5.2](https://github.com/k1LoW/gh-pr-reviews/compare/v0.5.1...v0.5.2) - 2026-03-06
### Fix bug 🐛
- feat: add OnPermissionRequest handler to Copilot session config by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/21

## [v0.5.1](https://github.com/k1LoW/gh-pr-reviews/compare/v0.5.0...v0.5.1) - 2026-03-06
### New Features 🎉
- feat: improve Copilot prompt to reduce unknown categories by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/20
### Dependency Updates ⬆️
- chore(deps): bump golang.org/x/term from 0.30.0 to 0.40.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/17
- chore(deps): bump github.com/github/copilot-sdk/go from 0.1.25 to 0.1.30 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/18
- chore(deps): bump the dependencies group with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/19

## [v0.5.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.4.0...v0.5.0) - 2026-02-18
### New Features 🎉
- fix: evaluate resolution status for question category via Copilot by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/15
### Other Changes
- docs: add Claude Code Skill example for triaging PR review comments by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/13

## [v0.4.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.3.0...v0.4.0) - 2026-02-18
### Breaking Changes 🛠
- feat: add colored Markdown output as default, move JSON to --json flag by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/8
- feat: change default copilot model to claude-haiku-4.5 by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/12
### Other Changes
- fix: improve markdown style by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/10
- feat: add shell completion for --copilot-model flag by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/11

## [v0.3.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.2.0...v0.3.0) - 2026-02-18
### New Features 🎉
- feat: add diff_hunk metadata to thread output by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/6

## [v0.2.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.1.0...v0.2.0) - 2026-02-18
### New Features 🎉
- feat: add path, line, and commit_id metadata to thread output by @k1LoW in https://github.com/k1LoW/gh-pr-reviews/pull/4

## [v0.1.0](https://github.com/k1LoW/gh-pr-reviews/compare/v0.0.1...v0.1.0) - 2026-02-18

## [v0.0.1](https://github.com/k1LoW/gh-pr-reviews/commits/v0.0.1) - 2026-02-18
### Dependency Updates ⬆️
- chore(deps): bump the dependencies group with 3 updates by @dependabot[bot] in https://github.com/k1LoW/gh-pr-reviews/pull/1
