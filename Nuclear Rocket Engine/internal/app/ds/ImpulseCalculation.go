package ds

import "time"

type ImpulseCalculation struct {
	ID           uint      `gorm:"primaryKey;autoIncrement"`
	UserID       uint      `gorm:"not null;index"`
	Status       string    `gorm:"size:64;default:DRAFT;not null; index:idx_status"`
	Temperature  float32   `gorm:"not null;default:0"`
	DateCreated  time.Time `gorm:"autoCreateTime;not null"`
	DateFormed   time.Time `gorm:"default:null"`
	DateAccepted time.Time `gorm:"default:null"`
	ModeratorID  *uint     `gorm:"index"`

	User      User `gorm:"foreignKey:UserID"`
	Moderator User `gorm:"foreignKey:ModeratorID"`

	Fields []ImpulseCalculationField `gorm:"foreignKey:ImpulseCalculationID"`
}

type ImpulseCalculationStatus string

const (
	DRAFT     ImpulseCalculationStatus = "DRAFT"
	DELETED   ImpulseCalculationStatus = "DELETED"
	FORMED    ImpulseCalculationStatus = "FORMED"
	REJECTED  ImpulseCalculationStatus = "REJECTED"
	COMPLETED ImpulseCalculationStatus = "COMPLETED"
)
