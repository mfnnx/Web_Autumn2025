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

	// Перед заливкой очистим таблицу (опционально, но полезно для тестов)
	// db.Exec("TRUNCATE TABLE impulse_calculations RESTART IDENTITY CASCADE")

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

		// ✅ ЛОГИКА СТАТУСОВ С РЕАЛИСТИЧНЫМИ ДАТАМИ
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
	return nil
}

// ✅ НОВАЯ ФУНКЦИЯ: генерирует статус + даты по логике
func generateRealisticStatus() (status string, dateCreated, dateFormed, dateAccepted time.Time) {
	baseTime := time.Now().AddDate(0, 0, -rand.Intn(365)) // от сегодня до года назад

	// 70% DRAFT - только date_created
	if rand.Float64() < 0.7 {
		return "DRAFT", baseTime, time.Time{}, time.Time{}
	}

	// 20% FORMED - date_created + date_formed
	if rand.Float64() < 0.9 {
		formedTime := baseTime.Add(time.Duration(rand.Intn(7*24)) * time.Hour) // +1-7 дней
		return "FORMED", baseTime, formedTime, time.Time{}
	}

	// 7% COMPLETED - все даты
	if rand.Float64() < 0.97 {
		formedTime := baseTime.Add(time.Duration(rand.Intn(7*24)) * time.Hour)
		acceptedTime := formedTime.Add(time.Duration(rand.Intn(3*24)) * time.Hour) // +1-3 дня
		return "COMPLETED", baseTime, formedTime, acceptedTime
	}

	// 3% REJECTED - все даты
	formedTime := baseTime.Add(time.Duration(rand.Intn(7*24)) * time.Hour)
	acceptedTime := formedTime.Add(time.Duration(rand.Intn(3*24)) * time.Hour)
	return "REJECTED", baseTime, formedTime, acceptedTime
}
