package models

import "time"

type AlertEvent struct {
	ID          int64     `json:"id"`
	RuleID      int64     `json:"rule_id"`
	RuleName    string    `json:"rule_name"`
	LogEntryID  int64     `json:"log_entry_id"`
	Message     string    `json:"message"`
	TriggeredAt time.Time `json:"triggered_at"`
	Status      string    `json:"status"`
}