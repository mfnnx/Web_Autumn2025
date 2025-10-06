package repository

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"fmt"
	"strings"
)

// Каталог газов — аналог GetUtilityServices
func (r *Repository) GetGases() ([]ds.Gas, error) {
	var gases []ds.Gas
	if err := r.db.Find(&gases).Error; err != nil {
		return nil, err
	}
	if len(gases) == 0 {
		return nil, fmt.Errorf("список газов пуст")
	}
	return gases, nil
}

// Газ по ID — аналог GetUtilityServiceByID
func (r *Repository) GetGasByID(id uint32) (ds.Gas, error) {
	var g ds.Gas
	if err := r.db.First(&g, "id = ?", id).Error; err != nil {
		return ds.Gas{}, err
	}
	return g, nil
}

func (r *Repository) SearchGases(title string) ([]ds.Gas, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return r.GetGases()
	}

	var gases []ds.Gas
	if err := r.db.
		Model(&ds.Gas{}).
		Where("title ILIKE ?", "%"+title+"%").
		Order("id").
		Find(&gases).Error; err != nil {
		return nil, err
	}
	return gases, nil
}
