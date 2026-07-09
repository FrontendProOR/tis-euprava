package service

import (
	"errors"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/repository"

	"github.com/google/uuid"
)

// ZZSReportService receives and stores final reports sent by the ZZS service (UC 7).
type ZZSReportService struct {
	repo *repository.PostgresZZSReportRepository
}

func NewZZSReportService(repo *repository.PostgresZZSReportRepository) *ZZSReportService {
	return &ZZSReportService{repo: repo}
}

func (s *ZZSReportService) Receive(reportID, title, reportType, content string) (*domain.ZZSReport, error) {
	title = strings.TrimSpace(title)
	reportType = strings.TrimSpace(reportType)
	if title == "" {
		return nil, errors.New("title is required")
	}
	if reportType == "" {
		return nil, errors.New("type is required")
	}

	report := &domain.ZZSReport{
		ID:         uuid.NewString(),
		ReportID:   strings.TrimSpace(reportID),
		Title:      title,
		Type:       reportType,
		Content:    content,
		ReceivedAt: time.Now().UTC(),
	}

	if err := s.repo.Save(report); err != nil {
		return nil, err
	}

	return report, nil
}

func (s *ZZSReportService) List() ([]domain.ZZSReport, error) {
	return s.repo.List()
}
