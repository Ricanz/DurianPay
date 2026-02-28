package entity

import "time"

type Payment struct {
	ID        string
	Merchant  string
	Status    string
	Amount    int64
	CreatedAt time.Time
}
