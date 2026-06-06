package services

import (
	"fmt"
	"time"

	"github.com/logaggr/database"
	"github.com/logaggr/models"
)

type SourceService struct{}

func NewSourceService() *SourceService {
	return &SourceService{}
}

func (s *SourceService) Create(req *models.LogSourceRequest) (*models.LogSource, error) {
	if req.SourceType == "" {
		req.SourceType = "application"
	}
	if req.Status == "" {
		req.Status = "active"
	}

	result, err := database.DB.Exec(
		`INSERT INTO log_sources (name, source_type, endpoint, description, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.SourceType, req.Endpoint, req.Description, req.Status, time.Now(), time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("创建日志源失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return s.GetByID(id)
}

func (s *SourceService) GetByID(id int64) (*models.LogSource, error) {
	var src models.LogSource
	err := database.DB.QueryRow(
		`SELECT id, name, source_type, COALESCE(endpoint,''), COALESCE(description,''),
		        status, created_at, updated_at FROM log_sources WHERE id = ?`, id,
	).Scan(&src.ID, &src.Name, &src.SourceType, &src.Endpoint, &src.Description,
		&src.Status, &src.CreatedAt, &src.UpdatedAt)
	if err != nil {
		return nil, err
	}

	database.DB.QueryRow(
		"SELECT COUNT(*) FROM log_entries WHERE source_id = ?", id,
	).Scan(&src.LogCount)

	return &src, nil
}

func (s *SourceService) List() ([]models.LogSource, error) {
	rows, err := database.DB.Query(
		`SELECT id, name, source_type, COALESCE(endpoint,''), COALESCE(description,''),
		        status, created_at, updated_at FROM log_sources ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sources []models.LogSource
	for rows.Next() {
		var src models.LogSource
		if err := rows.Scan(&src.ID, &src.Name, &src.SourceType, &src.Endpoint,
			&src.Description, &src.Status, &src.CreatedAt, &src.UpdatedAt); err != nil {
			return nil, err
		}
		database.DB.QueryRow(
			"SELECT COUNT(*) FROM log_entries WHERE source_id = ?", src.ID,
		).Scan(&src.LogCount)
		sources = append(sources, src)
	}

	if sources == nil {
		sources = []models.LogSource{}
	}
	return sources, nil
}

func (s *SourceService) Update(id int64, req *models.LogSourceRequest) (*models.LogSource, error) {
	_, err := database.DB.Exec(
		`UPDATE log_sources SET name=?, source_type=?, endpoint=?, description=?, status=?, updated_at=?
		 WHERE id=?`,
		req.Name, req.SourceType, req.Endpoint, req.Description, req.Status, time.Now(), id,
	)
	if err != nil {
		return nil, fmt.Errorf("更新日志源失败: %w", err)
	}
	return s.GetByID(id)
}

func (s *SourceService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM log_sources WHERE id = ?", id)
	return err
}