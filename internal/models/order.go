package models

import "time"

type Order struct {
	ID         int64
	Number     string
	UserID     int64
	Status     string
	Accrual    *float64
	UploadedAt time.Time
}
