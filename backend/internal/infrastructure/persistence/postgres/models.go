package postgres

import (
	"encoding/json"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"gorm.io/gorm"
)

// articleModel GORM 文章模型
type articleModel struct {
	ID          int64     `gorm:"primaryKey;autoIncrement"`
	Title       string    `gorm:"type:varchar(500);not null"`
	Summary     string    `gorm:"type:text"`
	Source      string    `gorm:"type:varchar(100);not null;index"`
	SourceName  string    `gorm:"type:varchar(200)"`
	SourceID    string    `gorm:"type:varchar(500)"`
	URL         string    `gorm:"type:varchar(1000);not null;uniqueIndex"`
	ExternalID  string    `gorm:"type:varchar(500);index"`
	PublishedAt time.Time `gorm:"type:timestamptz;index"`
	CreatedAt   time.Time `gorm:"type:timestamptz;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;autoUpdateTime"`
}

func (articleModel) TableName() string { return "articles" }

func (m *articleModel) toDomain() *domainContent.Article {
	return &domainContent.Article{
		ID:          m.ID,
		Title:       m.Title,
		Summary:     m.Summary,
		Source:      m.Source,
		SourceName:  m.SourceName,
		SourceID:    m.SourceID,
		URL:         m.URL,
		ExternalID:  m.ExternalID,
		PublishedAt: m.PublishedAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func toArticleModel(a *domainContent.Article) *articleModel {
	return &articleModel{
		ID:          a.ID,
		Title:       a.Title,
		Summary:     a.Summary,
		Source:      a.Source,
		SourceName:  a.SourceName,
		SourceID:    a.SourceID,
		URL:         a.URL,
		ExternalID:  a.ExternalID,
		PublishedAt: a.PublishedAt,
	}
}

// projectModel GORM 项目模型
type projectModel struct {
	ID          int64     `gorm:"primaryKey;autoIncrement"`
	Name        string    `gorm:"type:varchar(500);not null;uniqueIndex:uniq_projects_name_collected_at"`
	Description string    `gorm:"type:text"`
	URL         string    `gorm:"type:varchar(1000);not null"`
	Language    string    `gorm:"type:varchar(100);index"`
	Stars       int       `gorm:"default:0"`
	StarsToday  int       `gorm:"default:0"`
	Forks       int       `gorm:"default:0"`
	Topics      string    `gorm:"type:text"`
	CollectedAt time.Time `gorm:"type:date;not null;index;uniqueIndex:uniq_projects_name_collected_at"`
	CreatedAt   time.Time `gorm:"type:timestamptz;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;autoUpdateTime"`
}

func (projectModel) TableName() string { return "projects" }

func (m *projectModel) toDomain() *domainContent.Project {
	var topics []string
	if m.Topics != "" {
		_ = json.Unmarshal([]byte(m.Topics), &topics)
	}
	if topics == nil {
		topics = []string{}
	}
	return &domainContent.Project{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		URL:         m.URL,
		Language:    m.Language,
		Stars:       m.Stars,
		StarsToday:  m.StarsToday,
		Forks:       m.Forks,
		Topics:      topics,
		CollectedAt: m.CollectedAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func toProjectModel(p *domainContent.Project) *projectModel {
	topicsJSON, _ := json.Marshal(p.Topics)
	return &projectModel{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		URL:         p.URL,
		Language:    p.Language,
		Stars:       p.Stars,
		StarsToday:  p.StarsToday,
		Forks:       p.Forks,
		Topics:      string(topicsJSON),
		CollectedAt: p.CollectedAt,
	}
}

// collectionRunModel GORM 采集运行记录模型
type collectionRunModel struct {
	ID          int64      `gorm:"primaryKey;autoIncrement"`
	TriggerType string     `gorm:"type:varchar(20);not null"`
	Status      string     `gorm:"type:varchar(20);not null"`
	StartedAt   time.Time  `gorm:"type:timestamptz;not null"`
	FinishedAt  *time.Time `gorm:"type:timestamptz"`
	DurationMs  *int       `gorm:"type:integer"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;autoCreateTime"`
}

func (collectionRunModel) TableName() string { return "collection_runs" }

func (m *collectionRunModel) toDomain() *domainCollection.CollectionRun {
	return &domainCollection.CollectionRun{
		ID:          m.ID,
		TriggerType: m.TriggerType,
		Status:      m.Status,
		StartedAt:   m.StartedAt,
		FinishedAt:  m.FinishedAt,
		DurationMs:  m.DurationMs,
		CreatedAt:   m.CreatedAt,
	}
}

func toCollectionRunModel(r *domainCollection.CollectionRun) *collectionRunModel {
	return &collectionRunModel{
		ID:          r.ID,
		TriggerType: r.TriggerType,
		Status:      r.Status,
		StartedAt:   r.StartedAt,
		FinishedAt:  r.FinishedAt,
		DurationMs:  r.DurationMs,
	}
}

// sourceResultModel GORM 各源采集结果模型
type sourceResultModel struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	RunID        int64     `gorm:"not null;index"`
	Source       string    `gorm:"type:varchar(100);not null"`
	Status       string    `gorm:"type:varchar(20);not null"`
	ItemCount    int       `gorm:"default:0"`
	RawBytes     int       `gorm:"default:0"`
	ErrorMessage string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"type:timestamptz;autoCreateTime"`
}

func (sourceResultModel) TableName() string { return "collection_source_results" }

func (m *sourceResultModel) toDomain() *domainCollection.SourceResult {
	return &domainCollection.SourceResult{
		ID:           m.ID,
		RunID:        m.RunID,
		Source:       m.Source,
		Status:       m.Status,
		ItemCount:    m.ItemCount,
		RawBytes:     m.RawBytes,
		ErrorMessage: m.ErrorMessage,
	}
}

func toSourceResultModel(r *domainCollection.SourceResult) *sourceResultModel {
	return &sourceResultModel{
		RunID:        r.RunID,
		Source:       r.Source,
		Status:       r.Status,
		ItemCount:    r.ItemCount,
		RawBytes:     r.RawBytes,
		ErrorMessage: r.ErrorMessage,
	}
}

// Ensure models implement interfaces
var _ = &gorm.DB{}
