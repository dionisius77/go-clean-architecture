package pg_dorm

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	CreatedAt time.Time      `gorm:"type:timestamptz;not null;default:now()"`
	CreatedBy *uuid.UUID     `gorm:"type:uuid"`
	UpdatedAt time.Time      `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedBy *uuid.UUID     `gorm:"type:uuid"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	DeletedBy *uuid.UUID     `gorm:"type:uuid"`
}
