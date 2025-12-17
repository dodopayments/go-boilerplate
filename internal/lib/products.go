package lib

type Product struct {
	ProductID   string   `json:"product_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       int64    `json:"price"`
	Features    []string `json:"features"`
}

var Products = []Product{
	{
		ProductID:   "pdt_001",
		Name:        "Test Product",
		Description: "One-time purchase for testing",
		Price:       1000,
		Features: []string{
			"E-Book access",
			"Digital download",
			"Instant delivery",
			"Full support",
		},
	},
}
