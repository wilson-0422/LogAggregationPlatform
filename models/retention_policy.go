package models

import "time"

type RetentionPolicy struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	LogLevel       string     `json:"log_level"`
	RetentionDays  int        `json:"retention_days"`
	Status         string     `json:"status"`
	LastExecutedAt *time.Time `json:"last_executed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type RetentionPolicyRequest struct {
	Name          string `form:"name" json:"name" binding:"required"`
	LogLevel      string `form:"log_level" json:"log_level"`
	RetentionDays int    `form:"retention_days" json:"retention_days" binding:"required"`
	Status        string `form:"status" json:"status"`
}