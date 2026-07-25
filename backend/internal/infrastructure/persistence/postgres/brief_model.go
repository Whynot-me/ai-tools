package postgres

import (
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
)

// briefModel GORM 简报模型
type briefModel struct {
	ID           int64      `gorm:"primaryKey;autoIncrement"`
	Date         string     `gorm:"type:date;not null;uniqueIndex:uniq_briefs_date"`
	Content      string     `gorm:"type:text"`
	Status       string     `gorm:"type:varchar(20);not null;default:generating"`
	LLMProvider  string     `gorm:"type:varchar(50)"`
	ErrorMessage string     `gorm:"type:text"`
	GeneratedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;autoUpdateTime"`
}

func (briefModel) TableName() string { return "briefs" }

func (m *briefModel) toDomain() *domainBrief.Brief {
	return &domainBrief.Brief{
		ID:           m.ID,
		Date:         m.Date,
		Content:      m.Content,
		Status:       domainBrief.BriefStatus(m.Status),
		LLMProvider:  m.LLMProvider,
		ErrorMessage: m.ErrorMessage,
		GeneratedAt:  m.GeneratedAt,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func toBriefModel(b *domainBrief.Brief) *briefModel {
	return &briefModel{
		ID:           b.ID,
		Date:         b.Date,
		Content:      b.Content,
		Status:       string(b.Status),
		LLMProvider:  b.LLMProvider,
		ErrorMessage: b.ErrorMessage,
		GeneratedAt:  b.GeneratedAt,
	}
}
