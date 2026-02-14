package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/google/uuid"
)

type BasicValidator struct {
	jobID uuid.UUID
}

func NewBasicValidator(jobID uuid.UUID) *BasicValidator {
	return &BasicValidator{
		jobID: jobID,
	}
}

func (v *BasicValidator) Validate(ctx context.Context, row map[string]string, rowNumber int) (*domain.ImportedData, error) {
	name := strings.TrimSpace(row["name"])
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	email := strings.TrimSpace(row["email"])
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}
	if !isValidEmail(email) {
		return nil, fmt.Errorf("invalid email format")
	}

	phone := strings.TrimSpace(row["phone"])
	address := strings.TrimSpace(row["address"])

	amountStr := strings.TrimSpace(row["amount"])
	var amount float64
	if amountStr != "" {
		parsedAmount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid amount format: %w", err)
		}
		amount = parsedAmount
	}

	return &domain.ImportedData{
		ID:        uuid.New(),
		JobID:     v.jobID,
		Name:      name,
		Email:     email,
		Phone:     phone,
		Address:   address,
		Amount:    amount,
		CreatedAt: time.Now(),
	}, nil
}

func (v *BasicValidator) ValidateBatch(ctx context.Context, rows []map[string]string, startRowNumber int) ([]*domain.ImportedData, []*domain.JobError, error) {
	var validData []*domain.ImportedData
	var errors []*domain.JobError

	for i, row := range rows {
		rowNumber := startRowNumber + i

		data, err := v.Validate(ctx, row, rowNumber)
		if err != nil {
			errors = append(errors, &domain.JobError{
				JobID:        v.jobID,
				RowNumber:    rowNumber,
				ErrorMessage: err.Error(),
				RawData:      convertToAnyMap(row),
				CreatedAt:    time.Now(),
			})
			continue
		}

		validData = append(validData, data)
	}

	return validData, errors, nil
}

func isValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

func convertToAnyMap(m map[string]string) map[string]any {
	result := make(map[string]any, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}
