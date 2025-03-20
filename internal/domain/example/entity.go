package example

import (
	"time"

	"gorm.io/gorm"
)

type Example struct {
	ID        uint           `gorm:"column:id;primaryKey" json:"id"`
	Name      *string        `gorm:"column:name" json:"name"`
	Status    int            `gorm:"column:status;NOT NULL;DEFAULT:0" json:"status"`
	CreatedAt time.Time      `gorm:"column:created_at;NOT NULL;DEFAULT:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;NOT NULL;DEFAULT:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at" json:"deleted_at" swaggerignore:"true"`
}

func (Example) TableName() string {
	return "examples"
}
