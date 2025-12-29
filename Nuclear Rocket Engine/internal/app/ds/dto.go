package ds

import "time"

// User DTOs
type UserDTO struct {
	ID          uint   `json:"id"`
	Login       string `json:"login"`
	IsModerator bool   `json:"is_moderator"`
}

type UserRegisterRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserLoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserUpdateRequest struct {
	Login       *string `json:"login"`
	Password    *string `json:"password"`
	IsModerator *bool   `json:"is_moderator"`
}

// Gas DTOs
type GasDTO struct {
	ID          uint32   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ImageURL    *string  `json:"image_url"`
	MolarMass   *float32 `json:"molar_mass,omitempty"`
}

type GasCreateRequest struct {
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description" binding:"required"`
	ImageURL    *string  `json:"image_url"`
	MolarMass   *float32 `json:"molar_mass,omitempty"`
}

type GasUpdateRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	ImageURL    *string `json:"image_url"`
}

// ImpulseCalculation DTOs
type ImpulseCalculationDTO struct {
	ID           uint       `json:"id"`
	UserID       uint       `json:"user_id"`
	Status       string     `json:"status"`
	Temperature  float32    `json:"temperature"`
	DateCreated  time.Time  `json:"date_created"`
	DateFormed   *time.Time `json:"date_formed"`
	DateAccepted *time.Time `json:"date_accepted"`
	ModeratorID  *uint      `json:"moderator_id"`

	User      *UserDTO                     `json:"user,omitempty"`
	Moderator *UserDTO                     `json:"moderator,omitempty"`
	Fields    []ImpulseCalculationFieldDTO `json:"fields,omitempty"`
}

type ImpulseCalculationCreateRequest struct {
	UserID uint                                 `json:"user_id" binding:"required"`
	Fields []ImpulseCalculationFieldItemRequest `json:"fields" binding:"required"`
}

type ImpulseCalculationUpdateRequest struct {
	Temperature *float32 `json:"temperature"`
}

// ImpulseCalculationField DTOs
type ImpulseCalculationFieldDTO struct {
	ImpulseCalculationID uint    `json:"impulse_calculation_id"`
	GasID                uint32  `json:"gas_id"`
	Mass                 float32 `json:"mass"`
	Impulse              float32 `json:"impulse"`

	Gas *GasDTO `json:"gas,omitempty"`
}

type ImpulseCalculationFieldUpdateRequest struct {
	Mass    *float32 `json:"mass"`
	Impulse *float32 `json:"impulse"`
}

type ImpulseCalculationFieldItemRequest struct {
	GasID uint32  `json:"gas_id" binding:"required"`
	Mass  float32 `json:"mass" binding:"required"`
}

// Cart DTOs
type CartBadgeDTO struct {
	CalculationID *uint `json:"calculation_id"`
	Count         int   `json:"count"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// Auth DTOs
type LoginResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

// Pagination DTO
type PaginatedResponse struct {
	Items interface{} `json:"items"`
	Total int64       `json:"total"`
}

// ImpulseCalculation Status Update
type ImpulseCalculationStatusUpdateRequest struct {
	Status string `json:"status" binding:"required"` // "FORMED" | "REJECTED" | "COMPLETED"
}

// Stats DTO
type ImpulseCalculationStatsDTO struct {
	TotalCalculations int     `json:"total_calculations"`
	TotalImpulse      float64 `json:"total_impulse"`
	DraftCount        int     `json:"draft_count"`
	FormedCount       int     `json:"formed_count"`
	CompletedCount    int     `json:"completed_count"`
}

// Статистика по юзеру (для сайдбара)
type UserStatDTO struct {
	UserID int   `json:"user_id"`
	Count  int64 `json:"count"`
}

// Ответ списка заявок: сам список + общее кол-во + статистика по юзерам
