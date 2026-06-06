package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/logaggr/database"
	"github.com/logaggr/models"
)

type RetentionService struct{}

type sqlNullTime struct {
	Time  time.Time
	Valid bool
}

func (nt *sqlNullTime) Scan(value interface{}) error {
	if value == nil {
		nt.Valid = false
		return nil
	}
	nt.Valid = true
	switch v := value.(type) {
	case time.Time:
		nt.Time = v
	case string:
		t, err := time.Parse("2006-01-02 15:04:05", v)
		if err != nil {
			return err
		}
		nt.Time = t
	}
	return nil
}

var _ sql.Scanner = (*sqlNullTime)(nil)

func NewRetentionService() *RetentionService {
	return &RetentionService{}
}

func (s *RetentionService) Create(req *models.RetentionPolicyRequest) (*models.RetentionPolicy, error) {
	if req.LogLevel == "" {
		req.LogLevel = "ALL"
	}
	if req.Status == "" {
		req.Status = "active"
	}

	result, err := database.DB.Exec(
		`INSERT INTO retention_policies (name, log_level, retention_days, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		req.Name, req.LogLevel, req.RetentionDays, req.Status, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("创建保留策略失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return s.GetByID(id)
}

func (s *RetentionService) GetByID(id int64) (*models.RetentionPolicy, error) {
	var p models.RetentionPolicy
	var lastExec sqlNullTime
	err := database.DB.QueryRow(
		`SELECT id, name, log_level, retention_days, status, last_executed_at, created_at, updated_at
		 FROM retention_policies WHERE id = ?`, id,
	).Scan(&p.ID, &p.Name, &p.LogLevel, &p.RetentionDays, &p.Status,
		&lastExec, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if lastExec.Valid {
		p.LastExecutedAt = &lastExec.Time
	}
	return &p, nil
}

func (s *RetentionService) List() ([]models.RetentionPolicy, error) {
	rows, err := database.DB.Query(
		`SELECT id, name, log_level, retention_days, status, last_executed_at, created_at, updated_at
		 FROM retention_policies ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []models.RetentionPolicy
	for rows.Next() {
		var p models.RetentionPolicy
		var lastExec sqlNullTime
		if err := rows.Scan(&p.ID, &p.Name, &p.LogLevel, &p.RetentionDays, &p.Status,
			&lastExec, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if lastExec.Valid {
			p.LastExecutedAt = &lastExec.Time
		}
		policies = append(policies, p)
	}

	if policies == nil {
		policies = []models.RetentionPolicy{}
	}
	return policies, nil
}

func (s *RetentionService) Update(id int64, req *models.RetentionPolicyRequest) (*models.RetentionPolicy, error) {
	_, err := database.DB.Exec(
		`UPDATE retention_policies SET name=?, log_level=?, retention_days=?, status=?, updated_at=?
		 WHERE id=?`,
		req.Name, req.LogLevel, req.RetentionDays, req.Status, time.Now(), id,
	)
	if err != nil {
		return nil, fmt.Errorf("更新保留策略失败: %w", err)
	}
	return s.GetByID(id)
}

func (s *RetentionService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM retention_policies WHERE id = ?", id)
	return err
}

func (s *RetentionService) Execute(id int64) (int64, error) {
	policy, err := s.GetByID(id)
	if err != nil {
		return 0, err
	}

	query := fmt.Sprintf(
		"DELETE FROM log_entries WHERE timestamp < datetime('now', '-%d days')",
		policy.RetentionDays,
	)

	if policy.LogLevel != "ALL" {
		query += " AND log_level = ?"
		result, err := database.DB.Exec(query, policy.LogLevel)
		if err != nil {
			return 0, err
		}
		affected, _ := result.RowsAffected()
		database.DB.Exec(
			"UPDATE retention_policies SET last_executed_at = ? WHERE id = ?",
			time.Now(), id,
		)
		log.Printf("保留策略 [%s] 执行完成，删除 %d 条日志", policy.Name, affected)
		return affected, nil
	}

	result, err := database.DB.Exec(query)
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	database.DB.Exec(
		"UPDATE retention_policies SET last_executed_at = ? WHERE id = ?",
		time.Now(), id,
	)
	log.Printf("保留策略 [%s] 执行完成，删除 %d 条日志", policy.Name, affected)
	return affected, nil
}

func (s *RetentionService) ExecuteAll() map[string]int64 {
	results := make(map[string]int64)
	policies, err := s.List()
	if err != nil {
		return results
	}

	for _, p := range policies {
		if p.Status != "active" {
			continue
		}
		affected, err := s.Execute(p.ID)
		if err != nil {
			log.Printf("执行保留策略 [%s] 失败: %v", p.Name, err)
		}
		results[p.Name] = affected
	}
	return results
}