# bug-fixes Specification

## Purpose
TBD - created by archiving change fix-code-review-bugs. Update Purpose after archive.
## Requirements
### Requirement: Mock mode auto-detection
The frontend SHALL correctly detect whether to use mock mode regardless of whether the NUXT_PUBLIC_USE_MOCK environment variable is set or unset, and regardless of its type (boolean from nuxt.config or string from env).

#### Scenario: No env var set
- **WHEN** `NUXT_PUBLIC_USE_MOCK` is not set in environment
- **THEN** mock mode SHALL be active (`useMock === true`)

#### Scenario: Env var set to true
- **WHEN** `NUXT_PUBLIC_USE_MOCK=true` is set
- **THEN** mock mode SHALL be active

#### Scenario: Env var set to false
- **WHEN** `NUXT_PUBLIC_USE_MOCK=false` is set
- **THEN** mock mode SHALL NOT be active (real API mode)

### Requirement: Parse number resilience
The GitHub Trending collector SHALL gracefully handle empty or whitespace-only text when parsing numeric fields (stars, forks, stars today).

#### Scenario: Empty text
- **WHEN** the HTML parser encounters an empty text node in a numeric field
- **THEN** the parser SHALL return 0 instead of panicking with index out of range

#### Scenario: Whitespace-only text
- **WHEN** the HTML parser encounters whitespace-only text in a numeric field
- **THEN** the parser SHALL return 0 instead of panicking

### Requirement: Story ID in error logs
The Hacker News collector SHALL include the actual story ID in error logs when a story fetch fails.

#### Scenario: Fetch failure
- **WHEN** `fetchStory` returns an error for a specific story ID
- **THEN** the error log SHALL contain that story ID rather than a placeholder 0

#### Scenario: Successful fetch
- **WHEN** `fetchStory` succeeds and the story is not AI-relevant
- **THEN** the collector SHALL continue to the next story without logging an error

