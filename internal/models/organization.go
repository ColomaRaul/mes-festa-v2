package models

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name" binding:"required"`
	Status    string    `gorm:"type:varchar(50);default:'active'" json:"status" omitzero:"true"`
	CreatedAt time.Time `json:"created_at" omitzero:"true"`
	UpdatedAt time.Time `json:"updated_at" omitzero:"true"`
}

func (Organization) TableName() string {
	return "organization"
}
