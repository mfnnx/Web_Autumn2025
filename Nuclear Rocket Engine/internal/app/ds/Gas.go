package ds

type Gas struct {
	ID          uint32 `gorm:"primaryKey;autoIncrement"`
	Title       string `gorm:"size:256;not null"`
	Description string `gorm:"type:text"`
	ImageURL    string `gorm:"size:512;default:null"`
}
