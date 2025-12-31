package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"Nuclear_Rocket_Engine/internal/app/ds"
	"Nuclear_Rocket_Engine/internal/app/dsn"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	fmt.Println("Подключение к БД успешно.")

	if err := seedBigData(db); err != nil {
		log.Fatal("Ошибка при сидинге:", err)
	}
}

func seedBigData(db *gorm.DB) error {
	const totalRecords = 100000
	const batchSize = 2000

	fmt.Printf("Начинаем ДОБАВЛЕНИЕ %d записей (UserIDs 1-7)...\n", totalRecords)
	start := time.Now()

	rand.Seed(time.Now().UnixNano())
	calculations := make([]ds.ImpulseCalculation, 0, batchSize)

	for i := 0; i < totalRecords; i++ {
		userID := uint(rand.Intn(7) + 1)
		status, dateCreated, dateFormed, dateAccepted := generateRealisticStatus()

		calculations = append(calculations, ds.ImpulseCalculation{
			UserID:       userID,
			Status:       status,
			Temperature:  200 + rand.Float32()*100,
			DateCreated:  dateCreated,
			DateFormed:   dateFormed,
			DateAccepted: dateAccepted,
		})

		if len(calculations) >= batchSize {
			if err := db.Create(&calculations).Error; err != nil {
				return fmt.Errorf("ошибка вставки пачки %d: %w", i, err)
			}
			calculations = calculations[:0]
			fmt.Printf("\rПрогресс: %d / %d", i+1, totalRecords)
		}
	}

	if len(calculations) > 0 {
		db.Create(&calculations)
	}

	fmt.Printf("\nГотово! Времени прошло: %v\n", time.Since(start))

	fmt.Println("\nДобавляем поля для FORMED заявок...")
	if err := addFieldsToFormedCalculations(db); err != nil {
		return fmt.Errorf("ошибка добавления полей: %w", err)
	}

	fmt.Println("✅ Сидирование завершено - ТОЛЬКО FORMED заявки для ручного завершения!")
	return nil
}

func generateRealisticStatus() (status string, dateCreated, dateFormed, dateAccepted time.Time) {
	baseTime := time.Now().AddDate(0, 0, -rand.Intn(365))

	// ✅ НОВАЯ ЛОГИКА: 80% DRAFT, 19% FORMED, 1% REJECTED (БЕЗ COMPLETED!)
	if rand.Float64() < 0.8 {
		return "DRAFT", baseTime, time.Time{}, time.Time{}
	}
	if rand.Float64() < 0.99 {
		formedTime := baseTime.Add(time.Duration(rand.Intn(7*24)) * time.Hour)
		return "FORMED", baseTime, formedTime, time.Time{}
	}

	// 1% REJECTED
	formedTime := baseTime.Add(time.Duration(rand.Intn(7*24)) * time.Hour)
	acceptedTime := formedTime.Add(time.Duration(rand.Intn(3*24)) * time.Hour)
	return "REJECTED", baseTime, formedTime, acceptedTime
}

// ✅ РАБОТАЕТ - поля добавлены
func addFieldsToFormedCalculations(db *gorm.DB) error {
	type CalcID struct {
		ID uint `gorm:"primaryKey"`
	}

	var formedCalcIDs []CalcID
	if err := db.Model(&ds.ImpulseCalculation{}).
		Where("status = ?", "FORMED").
		Select("id").
		Find(&formedCalcIDs).Error; err != nil {
		return err
	}

	var gases []ds.Gas
	if err := db.Find(&gases).Error; err != nil {
		return fmt.Errorf("не удалось загрузить газы из БД: %w", err)
	}

	if len(gases) == 0 {
		fmt.Println("⚠️  В БД нет газов - пропускаем добавление полей")
		return nil
	}

	fmt.Printf("✅ Найдено %d газов, %d FORMED заявок\n", len(gases), len(formedCalcIDs))
	totalFields := 0

	for _, calcID := range formedCalcIDs {
		usedGasIDs := make(map[uint32]struct{})
		gasCount := 2 + rand.Intn(3)
		if gasCount > len(gases) {
			gasCount = len(gases)
		}

		for j := 0; j < gasCount; j++ {
			var gas ds.Gas
			attempts := 0
			for {
				gas = gases[rand.Intn(len(gases))]
				if _, exists := usedGasIDs[gas.ID]; !exists {
					usedGasIDs[gas.ID] = struct{}{}
					break
				}
				attempts++
				if attempts > 10 {
					gas = gases[0]
					break
				}
			}

			field := ds.ImpulseCalculationField{
				ImpulseCalculationID: calcID.ID,
				GasID:                gas.ID,
				Mass:                 gas.MolarMass * (1 + rand.Float32()*4),
				Impulse:              0,
			}

			if err := db.Create(&field).Error; err != nil {
				fmt.Printf("⚠️ Пропуск поля для заявки %d, газ %d\n", calcID.ID, gas.ID)
				continue
			}
			totalFields++
		}

		if totalFields%1000 == 0 {
			fmt.Printf("\rДобавлено %d полей...", totalFields)
		}
	}

	fmt.Printf("\n✅ Добавлено %d полей для %d FORMED заявок\n", totalFields, len(formedCalcIDs))
	return nil
}
