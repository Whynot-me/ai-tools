package postgres

import (
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
)

// briefModel GORM 简报模型
// Date 在数据库层是 Postgres `date` 类型，Go 端使用 time.Time 以让驱动正确序列化；
// domain 层 Brief.Date 仍是 YYYY-MM-DD 字符串，由 toDomain/toBriefModel 负责转换。
type briefModel struct {
	ID           int64      `gorm:"primaryKey;autoIncrement"`
	Date         time.Time  `gorm:"type:date;not null;uniqueIndex:uniq_briefs_date"`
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
		Date:         m.Date.Format("2006-01-02"),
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
	date, err := time.Parse("2006-01-02", b.Date)
	if err != nil {
		// Domain 提供了非法日期字符串时，回退为 UTC 当天，避免破坏写入。
		// 严格的输入校验应在 application/service 层完成（参见 brief_test.go）。
		date = time.Now().UTC()
	}
	return &briefModel{
		ID:           b.ID,
		Date:         date,
		Content:      b.Content,
		Status:       string(b.Status),
		LLMProvider:  b.LLMProvider,
		ErrorMessage: b.ErrorMessage,
		GeneratedAt:  b.GeneratedAt,
	}
}
