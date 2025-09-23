package repository

// Газ (рабочее тело)
type Gas struct {
	ID          int
	Title       string
	Description string
	ImageURL    string
	Mass        float32 // масса двигателя с топливом, т
	Impulse     float32 // импульс, Н·с
}

type Repository struct {
	gases []Gas
	cart  []int
}

func NewRepository() (*Repository, error) {
	return &Repository{
		gases: []Gas{
			{
				ID:          1,
				Title:       "Водород (H₂)",
				Description: "Самый лёгкий и распространённый элемент. В ядерном ракетном двигателе обеспечивает высокий удельный импульс.",
				ImageURL:    "http://localhost:9000/img/H.png",
				Mass:        20,
				Impulse:     900,
			},
			{
				ID:          2,
				Title:       "Гелий (He)",
				Description: "Инертный газ, безопасный и удобный в хранении, но даёт меньший импульс по сравнению с водородом.",
				ImageURL:    "http://localhost:9000/img/He.png",
				Mass:        22,
				Impulse:     500,
			},
			{
				ID:          3,
				Title:       "Неон (Ne)",
				Description: "Компромисс по характеристикам между лёгкостью и простотой хранения.",
				ImageURL:    "http://localhost:9000/img/Ne.png",
				Mass:        26,
				Impulse:     400,
			},
			{
				ID:          4,
				Title:       "Аргон (Ar)",
				Description: "Тяжёлый газ, легко хранится, но скорость истечения ниже.",
				ImageURL:    "http://localhost:9000/img/Ar.png",
				Mass:        28,
				Impulse:     350,
			},
			{
				ID:          5,
				Title:       "Ксенон (Xe)",
				Description: "Очень тяжёлый газ, удобен для электроракетных двигателей, но в NTR даёт низкий импульс.",
				ImageURL:    "http://localhost:9000/img/Xe.png",
				Mass:        30,
				Impulse:     300,
			},
		},
		cart: []int{1, 2, 3}, // пример: в корзине водород, гелий, неон
	}, nil
}

// --- Каталог ---
func (r *Repository) ListGases() []Gas {
	return r.gases
}

func (r *Repository) GetGasByID(id int) (Gas, bool) {
	for _, g := range r.gases {
		if g.ID == id {
			return g, true
		}
	}
	return Gas{}, false
}

// --- Корзина ---
func (r *Repository) CartCount() int {
	return len(r.cart)
}

func (r *Repository) ListCartGases() []Gas {
	var result []Gas
	for _, id := range r.cart {
		if g, ok := r.GetGasByID(id); ok {
			result = append(result, g)
		}
	}
	return result
}

func (r *Repository) AddToCart(id int) {
	for _, g := range r.cart {
		if g == id {
			return
		}
	}
	r.cart = append(r.cart, id)
}

func (r *Repository) RemoveFromCart(id int) {
	out := r.cart[:0]
	for _, g := range r.cart {
		if g != id {
			out = append(out, g)
		}
	}
	r.cart = out
}
