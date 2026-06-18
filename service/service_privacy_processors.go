package service

import (
	"context"
	"strings"

	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
	"github.com/rnikrozoft/pramool-backoffice-core/repository"
)

func (s *Service) ListDataProcessorsAdmin(ctx context.Context) (*dto.DataProcessorAdminListResponse, error) {
	rows, err := s.repo.ListDataProcessors(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.DataProcessorAdminItem, 0, len(rows))
	for _, row := range rows {
		item := dto.DataProcessorAdminItem{
			ProcessorID:    row.ProcessorID,
			Name:           row.Name,
			Purpose:        row.Purpose,
			DataCategories: row.DataCategories,
			Location:       row.Location,
			DPAStatus:      row.DPAStatus,
			IsActive:       row.IsActive,
			SortOrder:      row.SortOrder,
		}
		if row.PrivacyURL != nil {
			item.PrivacyURL = *row.PrivacyURL
		}
		items = append(items, item)
	}
	return &dto.DataProcessorAdminListResponse{Items: items}, nil
}

func (s *Service) CreateDataProcessorAdmin(ctx context.Context, req dto.DataProcessorAdminItem) (*dto.DataProcessorAdminItem, error) {
	row := repository.DataProcessorRow{
		Name:           strings.TrimSpace(req.Name),
		Purpose:        strings.TrimSpace(req.Purpose),
		DataCategories: strings.TrimSpace(req.DataCategories),
		Location:       strings.TrimSpace(req.Location),
		DPAStatus:      strings.TrimSpace(req.DPAStatus),
		IsActive:       req.IsActive,
		SortOrder:      req.SortOrder,
	}
	if req.PrivacyURL != "" {
		url := strings.TrimSpace(req.PrivacyURL)
		row.PrivacyURL = &url
	}
	if row.DPAStatus == "" {
		row.DPAStatus = "pending"
	}
	created, err := s.repo.CreateDataProcessor(ctx, row)
	if err != nil {
		return nil, err
	}
	return dataProcessorAdminFromRow(*created), nil
}

func (s *Service) UpdateDataProcessorAdmin(ctx context.Context, id int, req dto.DataProcessorAdminItem) error {
	row := repository.DataProcessorRow{
		Name:           strings.TrimSpace(req.Name),
		Purpose:        strings.TrimSpace(req.Purpose),
		DataCategories: strings.TrimSpace(req.DataCategories),
		Location:       strings.TrimSpace(req.Location),
		DPAStatus:      strings.TrimSpace(req.DPAStatus),
		IsActive:       req.IsActive,
		SortOrder:      req.SortOrder,
	}
	if req.PrivacyURL != "" {
		url := strings.TrimSpace(req.PrivacyURL)
		row.PrivacyURL = &url
	}
	return s.repo.UpdateDataProcessor(ctx, id, row)
}

func (s *Service) DeleteDataProcessorAdmin(ctx context.Context, id int) error {
	return s.repo.DeleteDataProcessor(ctx, id)
}

func dataProcessorAdminFromRow(row repository.DataProcessorRow) *dto.DataProcessorAdminItem {
	item := &dto.DataProcessorAdminItem{
		ProcessorID:    row.ProcessorID,
		Name:           row.Name,
		Purpose:        row.Purpose,
		DataCategories: row.DataCategories,
		Location:       row.Location,
		DPAStatus:      row.DPAStatus,
		IsActive:       row.IsActive,
		SortOrder:      row.SortOrder,
	}
	if row.PrivacyURL != nil {
		item.PrivacyURL = *row.PrivacyURL
	}
	return item
}
