# brief-card-display Specification

## Purpose
TBD - created by archiving change redesign-brief-layout. Update Purpose after archive.
## Requirements
### Requirement: Section parser parses structured markdown into typed data

The frontend SHALL provide a `parseBrief(content: string): BriefSection[] | null` function that parses the LLM output markdown into structured section data.

#### Scenario: Parse standard structured markdown
- **WHEN** the content contains `## 💼 行业动态` followed by `1. [title](url): summary` items
- **THEN** the parser SHALL return a BriefSection array with type `news`, emoji `💼`, title `行业动态`, and parsed items with correct index/title/url/summary fields

#### Scenario: Parse all 4 section types
- **WHEN** the content contains all 4 emoji-prefixed sections
- **THEN** the parser SHALL correctly identify types: news, hackernews, arxiv, github

#### Scenario: Fallback on unparseable content
- **WHEN** the content has no recognizable section headers (e.g., old format, or LLM deviates)
- **THEN** the parser SHALL return `null`

#### Scenario: Partial parse failure
- **WHEN** one section has malformed items but others are valid
- **THEN** the parser SHALL return the valid sections and skip the malformed one (fail gracefully per section)

### Requirement: BriefCard renders cards per section with distinct visual themes

The BriefCard component SHALL render each parsed section as an independent card with distinct colors based on section type.

#### Scenario: Card layout with section cards
- **WHEN** `parseBrief()` returns 4 valid sections
- **THEN** the component SHALL render 4 cards, each with a header showing emoji + section title, followed by numbered items

#### Scenario: Section color themes
- **WHEN** rendering a section card
- **THEN** 行业动态 SHALL use blue theme, 社区热议 SHALL use amber theme, 论文速递 SHALL use emerald theme, 项目亮点 SHALL use violet theme

#### Scenario: Prose fallback for unparseable content
- **WHEN** `parseBrief()` returns `null` (old format or unrecognized content)
- **THEN** the component SHALL fall back to standard prose rendering via `marked` + `DOMPurify`

### Requirement: Brief detail page uses same card layout

The `/briefs/[date]` detail page SHALL render brief content using the same card layout as BriefCard.

#### Scenario: Detail page with cards
- **WHEN** viewing a brief detail page with parseable content
- **THEN** the content area SHALL render section cards instead of prose container

#### Scenario: Detail page fallback
- **WHEN** viewing a brief detail page with unparseable content
- **THEN** the content area SHALL fall back to prose container rendering

### Requirement: Brief items display index, title link, and summary

Each rendered item in a section card SHALL display the item index, a clickable title link, and the Chinese summary text.

#### Scenario: Item rendering
- **WHEN** a parsed item has index=1, title="OpenAI发布GPT-5", url="https://...", summary="最新一代..."
- **THEN** the rendered output SHALL show "①" as the index, a clickable link "[OpenAI发布GPT-5]" opening in new tab, and the summary text "最新一代..."

#### Scenario: External links open in new tab
- **WHEN** rendering any item link
- **THEN** the link SHALL have `target="_blank"` and `rel="noopener noreferrer"`

### Requirement: Items use circled number style for index

Item indices SHALL use circled numbers (①, ②, ③, ... ⑳) instead of regular digits.

#### Scenario: Circled number display
- **WHEN** rendering items 1-10
- **THEN** they SHALL display as ① through ⑩
- **WHEN** rendering items 11-20
- **THEN** they SHALL display as ⑪ through ⑳
- **WHEN** rendering items beyond 20
- **THEN** they SHALL display as regular numbers (21, 22, ...)

