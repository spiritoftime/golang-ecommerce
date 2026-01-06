package orders

type OrderItem struct {
	ProductID int64 `json:"productId"`
	Quantity  int64 `json:"quantity"`
}
type CreateOrderParams struct {
	CustomerID int64       `json:"customerId"`
	Items      []OrderItem `json:"items"`
}
