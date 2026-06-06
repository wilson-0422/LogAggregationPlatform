package models

import "time"

type LogSource struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	SourceType  string    `json:"source_type"`
	Endpoint    string    `json:"endpoint"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	LogCount    int64     `json:"log_count,omitempty"`
}

type LogSourceRequest struct {
	Name        string `form:"name" json:"name" binding:"required"`
	SourceType  string `form:"source_type" json:"source_type"`
	Endpoint    string `form:"endpoint" json:"endpoint"`
	Description string `form:"description" json:"description"`
	Status      string `form:"status" json:"status"`
}