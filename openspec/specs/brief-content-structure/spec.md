# brief-content-structure Specification

## Purpose
TBD - created by archiving change redesign-brief-layout. Update Purpose after archive.
## Requirements
### Requirement: LLM outputs structured markdown with emoji section headers

The brief generation prompt SHALL instruct the LLM to output sections with emoji + Chinese name headers in the format `## <emoji> <name>`.

#### Scenario: All four sections present
- **WHEN** the LLM generates a brief with data from all 4 sources (newsapi, hackernews, arxiv, github)
- **THEN** the output SHALL contain exactly 4 sections: `## 💼 行业动态`, `## 🗣 社区热议`, `## 📄 论文速递`, `## ⭐ 项目亮点`

### Requirement: Each section header uses correct emoji mapping

The prompt SHALL specify fixed emoji mappings for each category.

#### Scenario: Emoji mapping
- **WHEN** the section is about 行业动态
- **THEN** the header SHALL be `## 💼 行业动态`
- **WHEN** the section is about 社区热议
- **THEN** the header SHALL be `## 🗣 社区热议`
- **WHEN** the section is about 论文速递
- **THEN** the header SHALL be `## 📄 论文速递`
- **WHEN** the section is about 项目亮点
- **THEN** the header SHALL be `## ⭐ 项目亮点`

### Requirement: Item format with numbered links and Chinese summaries

Each item SHALL follow the format: `N. [title](url): Chinese summary (15-30 characters)`

#### Scenario: Standard item format
- **WHEN** the LLM outputs an item for any section
- **THEN** it SHALL use `N. [title](url): summary` format where N is the 1-based index

### Requirement: Summary statistics line at the end

The brief SHALL end with a summary line after a `---` separator, showing per-section counts.

#### Scenario: Summary line format
- **WHEN** the brief contains sections with items
- **THEN** after all sections, a `---` separator SHALL appear, followed by `今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条`

### Requirement: All items preserved without merging or deletion

The prompt SHALL explicitly instruct the LLM to preserve all input items without merging or deleting any.

#### Scenario: Item count preserved
- **WHEN** the input has M items in a section
- **THEN** the output SHALL have exactly M items in that section

### Requirement: Total word count 500-800 characters

The prompt SHALL specify total output length of 500-800 Chinese characters.

#### Scenario: Length compliance
- **WHEN** the LLM generates the brief
- **THEN** the total content SHALL be between 500-800 Chinese characters

