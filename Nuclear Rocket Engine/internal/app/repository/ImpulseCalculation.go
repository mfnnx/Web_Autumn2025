package repository

import (
	"Nuclear_Rocket_Engine/internal/app/ds"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaginatedCalculations struct {
	Items         []ds.ImpulseCalculation
	Total         int64
	QueryDuration time.Duration
}

type PostgresExplainResponse []struct {
	ExecutionTime float64 `json:"Execution Time"`
	PlanningTime  float64 `json:"Planning Time"`
}

type ExplainResult struct {
	ExecutionTime float64 `json:"Execution Time"`
	PlanningTime  float64 `json:"Planning Time"`
}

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

	// --- ИСПРАВЛЕНИЕ: ПРИНУДИТЕЛЬНО БЕРЕМ МАССУ ИЗ БД ---
	// Если у газа задана молярная масса, используем её вместо той, что пришла (1)
	if gas.MolarMass > 0 {
		mass = gas.MolarMass
	}
	// ----------------------------------------------------

	var existing ds.ImpulseCalculationField
	check := r.db.Where(
		"impulse_calculation_id = ? AND gas_id = ?",
		calcID, gasID,
	).First(&existing)

	if check.Error == nil {
		// Если газ уже есть, добавляем молярную массу к существующей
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
		Mass:                 mass, // Сюда теперь попадет gas.MolarMass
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

// Добавили userID int первым аргументом
// Добавили userID int первым аргументом
// Внешние функции (добавьте в начало файла repository)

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

func (r *Repository) GetUserStats() ([]ds.UserStatDTO, error) {
	var stats []ds.UserStatDTO
	err := r.db.Model(&ds.ImpulseCalculation{}).
		Select("user_id, count(*) as count").
		Where("status != ?", ds.DELETED).
		Group("user_id").
		Order("count DESC").
		Scan(&stats).Error
	return stats, err
}

// ВЕРХ ФАЙЛА - добавьте эти 2 функции ОДИН РАЗ
func applyDateFilter(q *gorm.DB, dateField, from, to string, mskLoc *time.Location) *gorm.DB {
	if from != "" {
		if fromTime, err := time.ParseInLocation("2006-01-02", from, mskLoc); err == nil {
			q = q.Where(fmt.Sprintf("%s >= ?", dateField), fromTime)
		}
	}
	if to != "" {
		if toTime, err := time.ParseInLocation("2006-01-02", to, mskLoc); err == nil {
			toTime = toTime.Add(24 * time.Hour)
			q = q.Where(fmt.Sprintf("%s < ?", dateField), toTime)
		}
	}
	return q
}

func applyDateFilterByStatus(q *gorm.DB, status, from, to string, mskLoc *time.Location) *gorm.DB {
	if from != "" || to != "" {
		if status == "" || status == "all" || strings.Contains(status, ",") {
			if from != "" {
				if fromTime, err := time.ParseInLocation("2006-01-02", from, mskLoc); err == nil {
					q = q.Where("(date_created >= ? OR date_formed >= ? OR date_accepted >= ?)", fromTime, fromTime, fromTime)
				}
			}
			if to != "" {
				if toTime, err := time.ParseInLocation("2006-01-02", to, mskLoc); err == nil {
					toTime = toTime.Add(24 * time.Hour)
					q = q.Where("(date_created < ? OR date_formed < ? OR date_accepted < ?)", toTime, toTime, toTime)
				}
			}
		} else {
			switch status {
			case "DRAFT":
				return applyDateFilter(q, "date_created", from, to, mskLoc)
			case "FORMED":
				return applyDateFilter(q, "date_formed", from, to, mskLoc)
			case "COMPLETED", "REJECTED":
				return applyDateFilter(q, "date_accepted", from, to, mskLoc)
			default:
				return applyDateFilter(q, "date_created", from, to, mskLoc)
			}
		}
	}
	return q
}

// ✅ ИСПРАВЛЕННАЯ GetImpulseCalculationsFiltered
func (r *Repository) GetImpulseCalculationsFiltered(userID int, status, from, to string, page, limit int, useIndex bool) (*PaginatedCalculations, error) {
	var calculations []ds.ImpulseCalculation
	var total int64

	mskLoc := time.FixedZone("MSK", 3*60*60)

	// 1. COUNT
	countQuery := r.db.Model(&ds.ImpulseCalculation{})
	if userID != 0 {
		countQuery = countQuery.Where("user_id = ?", userID)
	}
	if status != "" && status != "all" {
		if strings.Contains(status, ",") {
			statusList := strings.Split(status, ",")
			countQuery = countQuery.Where("status IN ?", statusList)
		} else {
			countQuery = countQuery.Where("status = ?", status)
		}
	}
	countQuery = applyDateFilterByStatus(countQuery, status, from, to, mskLoc) // ✅ БЕЗ &

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// 2. Основной запрос
	buildQuery := func(db *gorm.DB) *gorm.DB {
		q := db.Model(&ds.ImpulseCalculation{}).
			Preload("User").
			Preload("Moderator").
			Preload("Fields")

		if userID != 0 {
			q = q.Where("user_id = ?", userID)
		}
		if status != "" && status != "all" {
			if strings.Contains(status, ",") {
				statusList := strings.Split(status, ",")
				q = q.Where("status IN ?", statusList)
			} else {
				q = q.Where("status = ?", status)
			}
		}
		q = applyDateFilterByStatus(q, status, from, to, mskLoc) // ✅ БЕЗ &

		if useIndex {
			q = q.Order("id DESC")
		} else {
			q = q.Clauses(clause.OrderBy{
				Expression: clause.Expr{SQL: "(id + 0) DESC", WithoutParentheses: true},
			})
		}
		offset := (page - 1) * limit
		return q.Limit(limit).Offset(offset)
	}

	// 3-5. EXPLAIN (без изменений)
	dummy := []ds.ImpulseCalculation{}
	generatedSQL := r.db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return buildQuery(tx).Find(&dummy)
	})
	fmt.Printf("\n[DEBUG SQL] UseIndex=%v\nQuery: %s\n", useIndex, generatedSQL)

	var explainJSON string
	err := r.db.Raw("EXPLAIN (ANALYZE, FORMAT JSON) " + generatedSQL).Row().Scan(&explainJSON)
	var executionTimeMs float64
	if err == nil {
		var resp PostgresExplainResponse
		if json.Unmarshal([]byte(explainJSON), &resp) == nil && len(resp) > 0 {
			executionTimeMs = resp[0].ExecutionTime
		}
	} else {
		fmt.Printf("[EXPLAIN ERROR] %v\n", err)
		executionTimeMs = -1
	}

	if err := buildQuery(r.db).Find(&calculations).Error; err != nil {
		return nil, err
	}

	return &PaginatedCalculations{
		Items:         calculations,
		Total:         total,
		QueryDuration: time.Duration(executionTimeMs * float64(time.Millisecond)),
	}, nil
}

type ImpulseCalculationLite struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	Status       string    `json:"status"`
	Temperature  float32   `json:"temperature"`
	DateCreated  time.Time `json:"date_created"`
	DateFormed   time.Time `json:"date_formed"`
	DateAccepted time.Time `json:"date_accepted"`
	GasesCount   int       `json:"gases_count"`
}

// ✅ Добавь в repository/repository.go (в конец файла):
func (r *Repository) ListImpulseCalculationsLite() ([]ImpulseCalculationLite, error) {

	var result []struct {
		Calc       ImpulseCalculationLite `gorm:"embedded"`
		GasesCount int64
	}

	// ✅ ЧИСТЫЙ GORM как у всех методов - 2 запроса
	err := r.db.Model(&ds.ImpulseCalculation{}).
		Select("id, user_id, status, temperature, date_created, date_formed, date_accepted").
		Where("status != ?", ds.DELETED).
		Find(&result).Error

	if err != nil {
		return nil, err
	}

	// ✅ Второй запрос - COUNT полей
	var calcs []ImpulseCalculationLite
	for _, item := range result {
		var count int64
		r.db.Model(&ds.ImpulseCalculationField{}).
			Where("impulse_calculation_id = ?", item.Calc.ID).
			Count(&count)

		calc := item.Calc
		calc.GasesCount = int(count)
		calcs = append(calcs, calc)
	}

	return calcs, nil
}
