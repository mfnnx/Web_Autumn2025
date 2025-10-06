package ds

type ImpulseCalculationField struct {
	ImpulseCalculationID uint    `gorm:"primaryKey;autoIncrement:false"`
	GasID                uint32  `gorm:"primaryKey;autoIncrement:false"`
	Mass                 float32 `gorm:"default:0;not null"`
	Impulse              float32 `gorm:"default:0;not null"`

	ImpulseCalculation ImpulseCalculation `gorm:"foreignKey:ImpulseCalculationID"`
	Gas                Gas                `gorm:"foreignKey:GasID"`
}
