// internal/app/repository/impulse_application.go
package repository

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"fmt"

	"gorm.io/gorm"
)

func (r *Repository) GetImpulseCalculationByID(calcID uint) (ds.ImpulseCalculation, error) {
	var calc ds.ImpulseCalculation
	if err := r.db.
		Where("id = ? AND status <> ?", calcID, ds.DELETED).
		Preload("Fields.Gas").
		First(&calc).Error; err != nil {
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

func (r *Repository) CreateImpulseCalculation(userID uint) (ds.ImpulseCalculation, error) {
	calc := ds.ImpulseCalculation{
		UserID:      userID,
		Status:      string(ds.DRAFT),
		Temperature: 2800, // дефолт
	}
	if err := r.db.Create(&calc).Error; err != nil {
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

func (r *Repository) GetImpulseCalculationDraft(userID uint) (ds.ImpulseCalculation, error) {
	var calc ds.ImpulseCalculation
	if err := r.db.Where("user_id = ? AND status = ?", userID, ds.DRAFT).First(&calc).Error; err != nil {
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

func (r *Repository) CreateOrGetImpulseCalculation(userID uint) (ds.ImpulseCalculation, error) {
	calc, err := r.GetImpulseCalculationDraft(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.CreateImpulseCalculation(userID)
		}
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

// Обновить температуру заявки
func (r *Repository) UpdateCalculationTemperature(calcID uint, temperature float32) error {
	res := r.db.Model(&ds.ImpulseCalculation{}).
		Where("id = ? AND status <> ?", calcID, ds.DELETED).
		Update("temperature", temperature)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Добавить/обновить строку заявки (без температуры — она в самой заявке)
func (r *Repository) AddGasToCalculation(calcID uint, gasID uint32, mass float32) error {
	// Проверки на существование
	var calc ds.ImpulseCalculation
	if err := r.db.First(&calc, "id = ?", calcID).Error; err != nil {
		return fmt.Errorf("calculation not found: %w", err)
	}
	var gas ds.Gas
	if err := r.db.First(&gas, "id = ?", gasID).Error; err != nil {
		return fmt.Errorf("gas not found: %w", err)
	}

	// Попытка найти существующую строку
	var row ds.ImpulseCalculationField
	err := r.db.
		Where("impulse_calculation_id = ? AND gas_id = ?", calcID, gasID).
		First(&row).Error

	switch {
	case err == nil:
		row.Mass = mass
		// Impulse хранится как 0 — считаем при отображении
		row.Impulse = 0
		return r.db.Save(&row).Error

	case err == gorm.ErrRecordNotFound:
		item := ds.ImpulseCalculationField{
			ImpulseCalculationID: calcID,
			GasID:                gasID,
			Mass:                 mass,
			Impulse:              0,
		}
		return r.db.Create(&item).Error

	default:
		return err
	}
}

func (r *Repository) RemoveGasFromCalculation(calcID uint, gasID uint32) error {
	return r.db.Delete(&ds.ImpulseCalculationField{},
		"impulse_calculation_id = ? AND gas_id = ?",
		calcID, gasID,
	).Error
}

func (r *Repository) DeleteImpulseCalculation(calcID uint) error {
	res := r.db.Exec(
		"UPDATE impulse_calculations SET status = ? WHERE id = ? AND status <> ?",
		ds.DELETED, calcID, ds.DELETED,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
