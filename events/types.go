package events

import "time"

type OrderRequested struct {
	OrderID   int       `json:"order_id"`
	ProductID int       `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Requested time.Time `json:"requested_at"`
}

type StockReserved struct {
	OrderID  int       `json:"order_id"`
	Reserved time.Time `json:"reserved_at"`
}

type StockRejected struct {
	OrderID int       `json:"order_id"`
	Reason  string    `json:"reason"`
	Failed  time.Time `json:"failed_at"`
}

type OrderConfirmed struct {
	OrderID   int       `json:"order_id"`
	ProductID int       `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Confirmed time.Time `json:"confirmed_at"`
}

type OrderRejected struct {
	OrderID   int       `json:"order_id"`
	ProductID int       `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Reason    string    `json:"reason"`
	Rejected  time.Time `json:"rejected_at"`
}
