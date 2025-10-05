package repository

import (
	"fmt"
	"strings"
)

type ImpulseCalculation struct {
	Gases []ImpulseCalculationField
}

type ImpulseCalculationField struct {
	Gas     Gas
	Mass    float32
	Impulse float32
}

type Gas struct {
	ID          int
	Title       string
	Description string
	ImageURL    string
}

type Repository struct{}

var GasesMassive = []Gas{
	{
		ID:          1,
		Title:       "Водород (H₂)",
		Description: "Самый лёгкий и распространённый элемент. В ядерном ракетном двигателе обеспечивает высокий удельный импульс.",
		ImageURL:    "http://localhost:9000/img/H.png",
	},
	{
		ID:          2,
		Title:       "Гелий (He)",
		Description: "Инертный газ, безопасный и удобный в хранении, но даёт меньший импульс по сравнению с водородом.",
		ImageURL:    "http://localhost:9000/img/He.png",
	},
	{
		ID:          3,
		Title:       "Азот (N₂)",
		Description: "В ядерном ракетном двигателе азот используют главным образом как вспомогательный газ, а не как рабочее тело.",
		ImageURL:    "http://localhost:9000/img/N.webp",
	},
	{
		ID:          4,
		Title:       "Неон (Ne)",
		Description: "Компромисс по характеристикам между лёгкостью и простотой хранения.",
		ImageURL:    "http://localhost:9000/img/Ne.png",
	},
	{
		ID:          5,
		Title:       "Аргон (Ar)",
		Description: "Тяжёлый газ, легко хранится, но скорость истечения ниже.",
		ImageURL:    "http://localhost:9000/img/Ar.png",
	},
	{
		ID:          6,
		Title:       "Ксенон (Xe)",
		Description: "Очень тяжёлый газ, удобен для электроракетных двигателей, но в NTR даёт низкий импульс.",
		ImageURL:    "http://localhost:9000/img/Xe.png",
	},
}

var Impulse_Calculation = map[int]ImpulseCalculation{
	1: {
		Gases: []ImpulseCalculationField{
			{Gas: GasesMassive[0]},
			{Gas: GasesMassive[3]},
			{Gas: GasesMassive[5]},
		},
	},
}

func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

func (r *Repository) ListGases() ([]Gas, error) {
	if len(GasesMassive) == 0 {
		return nil, fmt.Errorf("Газов нет")
	}
	return GasesMassive, nil
}

func (r *Repository) GetGasByID(id int) (Gas, error) {
	for _, g := range GasesMassive {
		if g.ID == id {
			return g, nil
		}
	}
	return Gas{}, fmt.Errorf("Не найдено")
}

func (r *Repository) ListCartGases(id int) (ImpulseCalculation, error) {
	gases, ok := Impulse_Calculation[id]
	if !ok {
		return ImpulseCalculation{}, fmt.Errorf("Нет заявки")
	}
	return gases, nil
}

func (r *Repository) Search_Gas(title string) ([]Gas, error) {
	gases, err := r.ListGases()
	if err != nil {
		return nil, err
	}
	title = strings.ToLower(strings.TrimSpace(title))
	if title == "" {
		return gases, nil
	}

	var filtered []Gas
	for _, g := range gases {
		if strings.Contains(strings.ToLower(g.Title), title) {
			filtered = append(filtered, g)
		}
	}
	return filtered, nil
}
