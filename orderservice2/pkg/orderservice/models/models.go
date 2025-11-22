package models

type Product struct {
	ID string 			`json: "id"` 
	Name string 		`json: "name"`
	Price float64 		`json: "price"`
	StockQuantity int 	`json: "stock_quantity"`
}

type OrderItem struct {
	ProductId string 	`json: "product_id"`
	Quantity int 		`json: quantity`
	Price float64 		`json: price`
}

type Order sctuct {
	ID string 			`json: id`
	UserID string 		`json: user_id`
	Items []OrderItem	`json: items`
	Status string 		`json: status`
	TotalAmount float64	`json: total_amount`
	CreatedAt string	`json: created_at`
}