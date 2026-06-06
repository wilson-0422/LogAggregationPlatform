package services

import (
	"fmt"
	"time"

	"github.com/logaggr/database"
	"github.com/logaggr/models"
)

type AlertService struct{}

func NewAlertService() *AlertService {
	return &AlertService{}
}

func (s *AlertService) CreateRule(req *models.AlertRuleRequest) (*models.AlertRule, error) {
	if req.LogLevel == "" {
		req.LogLevel = "ERROR"
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.NotifyMethod == "" {
		req.NotifyMethod = "web"
	}
	if req.Threshold <= 0 {
		req.Threshold = 1
	}
	if req.WindowMinutes <= 0 {
		req.WindowMinutes = 5
	}

	result, err := database.DB.Exec(
		`INSERT INTO alert_rules (name, description, log_level, keyword, source_id,
		 threshold, window_minutes, status, notify_method, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.Description, req.LogLevel, req.Keyword, req.SourceID,
		req.Threshold, req.WindowMinutes, req.Status, req.NotifyMethod, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("创建告警规则失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return s.GetRuleByID(id)
}

func (s *AlertService) GetRuleByID(id int64) (*models.AlertRule, error) {
	var rule models.AlertRule
	err := database.DB.QueryRow(
		`SELECT r.id, r.name, COALESCE(r.description,''), r.log_level, COALESCE(r.keyword,''),
		        r.source_id, r.threshold, r.window_minutes, r.status, COALESCE(r.notify_method,'web'),
		        r.created_at, r.updated_at
		 FROM alert_rules r WHERE r.id = ?`, id,
	).Scan(&rule.ID, &rule.Name, &rule.Description, &rule.LogLevel, &rule.Keyword,
		&rule.SourceID, &rule.Threshold, &rule.WindowMinutes, &rule.Status, &rule.NotifyMethod,
		&rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return nil, err
	}

	s.fillSourceName(&rule)
	s.fillEventCount(&rule)

	return &rule, nil
}

func (s *AlertService) ListRules() ([]models.AlertRule, error) {
	rows, err := database.DB.Query(
		`SELECT r.id, r.name, COALESCE(r.description,''), r.log_level, COALESCE(r.keyword,''),
		        r.source_id, r.threshold, r.window_minutes, r.status, COALESCE(r.notify_method,'web'),
		        r.created_at, r.updated_at
		 FROM alert_rules r ORDER BY r.id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.AlertRule
	for rows.Next() {
		var rule models.AlertRule
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.LogLevel, &rule.Keyword,
			&rule.SourceID, &rule.Threshold, &rule.WindowMinutes, &rule.Status, &rule.NotifyMethod,
			&rule.CreatedAt, &rule.UpdatedAt); err != nil {
			return nil, err
		}
		s.fillSourceName(&rule)
		s.fillEventCount(&rule)
		rules = append(rules, rule)
	}

	if rules == nil {
		rules = []models.AlertRule{}
	}
	return rules, nil
}

func (s *AlertService) UpdateRule(id int64, req *models.AlertRuleRequest) (*models.AlertRule, error) {
	_, err := database.DB.Exec(
		`UPDATE alert_rules SET name=?, description=?, log_level=?, keyword=?, source_id=?,
		 threshold=?, window_minutes=?, status=?, notify_method=?, updated_at=?
		 WHERE id=?`,
		req.Name, req.Description, req.LogLevel, req.Keyword, req.SourceID,
		req.Threshold, req.WindowMinutes, req.Status, req.NotifyMethod, time.Now(), id,
	)
	if err != nil {
		return nil, fmt.Errorf("更新告警规则失败: %w", err)
	}
	return s.GetRuleByID(id)
}

func (s *AlertService) DeleteRule(id int64) error {
	_, err := database.DB.Exec("DELETE FROM alert_rules WHERE id = ?", id)
	return err
}

func (s *AlertService) CheckAndTrigger() ([]models.AlertEvent, error) {
	rules, err := s.ListRules()
	if err != nil {
		return nil, err
	}

	var events []models.AlertEvent
	for _, rule := range rules {
		if rule.Status != "active" {
			continue
		}

		query := `SELECT COUNT(*) FROM log_entries l WHERE 1=1`
		args := []interface{}{}

		if rule.LogLevel != "" && rule.LogLevel != "ALL" {
			query += " AND l.log_level = ?"
			args = append(args, rule.LogLevel)
		}
		if rule.Keyword != "" {
			query += " AND l.message LIKE ?"
			args = append(args, "%"+rule.Keyword+"%")
		}
		if rule.SourceID > 0 {
			query += " AND l.source_id = ?"
			args = append(args, rule.SourceID)
		}

		query += fmt.Sprintf(" AND l.timestamp >= datetime('now', '-%d minutes')", rule.WindowMinutes)

		var count int
		database.DB.QueryRow(query, args...).Scan(&count)

		if count >= rule.Threshold {
			var alreadyTriggered int
			database.DB.QueryRow(
				`SELECT COUNT(*) FROM alert_events
				 WHERE rule_id = ? AND triggered_at >= datetime('now', ?)`,
				rule.ID, fmt.Sprintf("-%d minutes", rule.WindowMinutes),
			).Scan(&alreadyTriggered)

			if alreadyTriggered == 0 {
				event := models.AlertEvent{
					RuleID:      rule.ID,
					RuleName:    rule.Name,
					Message:     fmt.Sprintf("告警规则 [%s] 触发: 在 %d 分钟内匹配到 %d 条日志 (阈值: %d)", rule.Name, rule.WindowMinutes, count, rule.Threshold),
					TriggeredAt: time.Now(),
					Status:      "triggered",
				}

				result, err := database.DB.Exec(
					`INSERT INTO alert_events (rule_id, rule_name, message, triggered_at, status)
					 VALUES (?, ?, ?, ?, ?)`,
					event.RuleID, event.RuleName, event.Message, event.TriggeredAt, event.Status,
				)
				if err != nil {
					continue
				}
				event.ID, _ = result.LastInsertId()
				events = append(events, event)
			}
		}
	}

	return events, nil
}

func (s *AlertService) ListEvents(ruleID int64, page, pageSize int) (*models.PaginatedResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	whereSQL := "1=1"
	args := []interface{}{}

	if ruleID > 0 {
		whereSQL += " AND rule_id = ?"
		args = append(args, ruleID)
	}

	var total int64
	database.DB.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM alert_events WHERE %s", whereSQL), args...,
	).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := database.DB.Query(
		fmt.Sprintf(
			`SELECT id, rule_id, COALESCE(rule_name,''), COALESCE(log_entry_id,0),
			        COALESCE(message,''), triggered_at, COALESCE(status,'triggered')
			 FROM alert_events WHERE %s ORDER BY triggered_at DESC LIMIT ? OFFSET ?`, whereSQL),
		append(args, pageSize, offset)...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.AlertEvent
	for rows.Next() {
		var e models.AlertEvent
		rows.Scan(&e.ID, &e.RuleID, &e.RuleName, &e.LogEntryID, &e.Message, &e.TriggeredAt, &e.Status)
		events = append(events, e)
	}

	if events == nil {
		events = []models.AlertEvent{}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &models.PaginatedResult{
		Data:       events,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *AlertService) fillSourceName(rule *models.AlertRule) {
	if rule.SourceID > 0 {
		var name string
		err := database.DB.QueryRow("SELECT name FROM log_sources WHERE id = ?", rule.SourceID).Scan(&name)
		if err == nil {
			rule.SourceName = name
		}
	}
}

func (s *AlertService) fillEventCount(rule *models.AlertRule) {
	var count int64
	database.DB.QueryRow("SELECT COUNT(*) FROM alert_events WHERE rule_id = ?", rule.ID).Scan(&count)
	rule.EventCount = count
}