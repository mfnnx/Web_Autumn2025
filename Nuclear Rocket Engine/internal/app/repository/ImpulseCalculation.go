package repository

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func (r *Repository) CreateImpulseCalculation(userID uint) (ds.ImpulseCalculation, error) {
	calc := ds.ImpulseCalculation{
		UserID:      userID,
		Status:      string(ds.DRAFT),
		Temperature: 2800,
		DateCreated: time.Now(),
	}
	if err := r.db.Create(&calc).Error; err != nil {
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

func (r *Repository) GetImpulseCalculationDraft(userID uint) (ds.ImpulseCalculation, error) {
	var calc ds.ImpulseCalculation
	err := r.db.
		Where("user_id = ? AND status = ?", userID, ds.DRAFT).
		First(&calc).Error
	if err != nil {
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

func (r *Repository) AddGasToCalculation(calcID uint, gasID uint32, mass float32) error {
	var calc ds.ImpulseCalculation
	if err := r.db.First(&calc, "id = ?", calcID).Error; err != nil {
		return err
	}

	var gas ds.Gas
	if err := r.db.Where("id = ?", gasID).First(&gas).Error; err != nil {
		return err
	}

	var existing ds.ImpulseCalculationField
	check := r.db.Where(
		"impulse_calculation_id = ? AND gas_id = ?",
		calcID, gasID,
	).First(&existing)

	if check.Error == nil {
		existing.Mass += mass
		// Impulse будет пересчитан при отображении
		existing.Impulse = 0
		return r.db.Save(&existing).Error
	}
	if check.Error != nil && check.Error != gorm.ErrRecordNotFound {
		return check.Error
	}

	item := ds.ImpulseCalculationField{
		ImpulseCalculationID: calcID,
		GasID:                gasID,
		Mass:                 mass,
		Impulse:              0,
	}
	return r.db.Create(&item).Error
}

func (r *Repository) RemoveGasFromImpulseCalculation(calcID uint, gasID uint32) error {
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

func (r *Repository) GetDraftCalculation(userID uint) (ds.ImpulseCalculation, error) {
	var calc ds.ImpulseCalculation
	err := r.db.Where("user_id = ? AND status = ?", userID, ds.DRAFT).First(&calc).Error
	if err != nil {
		return ds.ImpulseCalculation{}, err
	}
	return calc, nil
}

func (r *Repository) GetImpulseCalculationWithGases(calcID uint) (ds.ImpulseCalculation, error) {
	var calc ds.ImpulseCalculation
	err := r.db.Preload("Fields.Gas").Preload("User").Preload("Moderator").First(&calc, calcID).Error
	if err != nil {
		return ds.ImpulseCalculation{}, err
	}

	if calc.Status == string(ds.DELETED) {
		return ds.ImpulseCalculation{}, gorm.ErrRecordNotFound
	}

	return calc, nil
}

func (r *Repository) GetImpulseCalculationsFiltered(status, from, to string) ([]ds.ImpulseCalculation, error) {
	var calculations []ds.ImpulseCalculation
	query := r.db.Preload("User").Preload("Moderator")

	query = query.Where("status != ?", ds.DELETED)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if from != "" {
		if fromTime, err := time.Parse("2006-01-02", from); err == nil {
			query = query.Where("(status = ? AND date_created >= ?) OR (status != ? AND date_formed >= ?)",
				ds.DRAFT, fromTime, ds.DRAFT, fromTime)
		}
	}

	if to != "" {
		if toTime, err := time.Parse("2006-01-02", to); err == nil {
			query = query.Where("(status = ? AND date_created <= ?) OR (status != ? AND date_formed <= ?)",
				ds.DRAFT, toTime, ds.DRAFT, toTime)
		}
	}

	if err := query.Order("id DESC").Find(&calculations).Error; err != nil {
		return nil, err
	}

	return calculations, nil
}

func (r *Repository) UpdateImpulseCalculationUserFields(id uint, req ds.ImpulseCalculationUpdateRequest) error {
	updates := make(map[string]interface{})

	if req.Temperature != nil {
		updates["temperature"] = *req.Temperature
	}

	if len(updates) == 0 {
		return nil
	}

	return r.db.Model(&ds.ImpulseCalculation{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) FormImpulseCalculation(id uint, userID uint) error {
	var calc ds.ImpulseCalculation
	if err := r.db.First(&calc, id).Error; err != nil {
		return err
	}

	if calc.UserID != userID {
		return fmt.Errorf("only creator can form calculation")
	}

	if calc.Status != string(ds.DRAFT) {
		return fmt.Errorf("only draft calculations can be formed")
	}

	now := time.Now()
	return r.db.Model(&calc).Updates(map[string]interface{}{
		"status":      ds.FORMED,
		"date_formed": now,
	}).Error
}

func (r *Repository) ResolveImpulseCalculation(id uint, moderatorID uint, action string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var calc ds.ImpulseCalculation
		if err := tx.Preload("Fields.Gas").First(&calc, id).Error; err != nil {
			return err
		}

		if calc.Status != string(ds.FORMED) {
			return fmt.Errorf("only formed calculations can be resolved")
		}

		var moderator ds.User
		if err := tx.First(&moderator, moderatorID).Error; err != nil {
			return err
		}
		if !moderator.IsModerator {
			return fmt.Errorf("only moderators can resolve calculations")
		}

		now := time.Now()
		updates := map[string]interface{}{
			"moderator_id":  moderatorID,
			"date_accepted": now,
		}

		switch action {
		case "COMPLETED":
			updates["status"] = ds.COMPLETED
		case "REJECTED":
			updates["status"] = ds.REJECTED
		default:
			return fmt.Errorf("invalid action, must be COMPLETED or REJECTED")
		}

		return tx.Model(&calc).Updates(updates).Error
	})
}

func (r *Repository) LogicallyDeleteImpulseCalculation(calcID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var calc ds.ImpulseCalculation

		if err := tx.Preload("Fields").First(&calc, calcID).Error; err != nil {
			return err
		}

		updates := map[string]interface{}{
			"status":      ds.DELETED,
			"date_formed": time.Now(),
		}

		if err := tx.Model(&ds.ImpulseCalculation{}).Where("id = ?", calcID).Updates(updates).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *Repository) UpdateImpulseCalculationGas(calcID uint, gasID uint32, req ds.ImpulseCalculationFieldUpdateRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var link ds.ImpulseCalculationField
		if err := tx.Where("impulse_calculation_id = ? AND gas_id = ?", calcID, gasID).
			First(&link).Error; err != nil {
			return fmt.Errorf("gas not found in calculation: %w", err)
		}

		updates := make(map[string]interface{})

		if req.Mass != nil {
			updates["mass"] = *req.Mass
		}

		if req.Impulse != nil {
			updates["impulse"] = *req.Impulse
		}

		if len(updates) == 0 {
			return fmt.Errorf("no valid fields to update")
		}

		if err := tx.Model(&link).Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update gas in calculation: %w", err)
		}

		return nil
	})
}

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
