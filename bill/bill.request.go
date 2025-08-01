package bill

import "time"

type CreateBillRequest struct {
	Name     string                  `json:"name"`
	Currency Currency                `json:"currency"`
	Items    []CreateBillRequestItem `json:"items"`
}

type CreateBillRequestItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type CloseBillRequest struct {
	Date time.Time
}
