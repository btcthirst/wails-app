package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

func (s *ImportService) ProcessAccrualFile(ctx context.Context, fileID int64, sheetNames []string) error {
	slog.Info("Processing accrual file from database", "fileID", fileID)

	file, err := s.fileRepo.GetFileRaw(ctx, fileID)
	if err != nil {
		return fmt.Errorf("failed to get file raw: %w", err)
	}

	sheets, err := s.fileRepo.GetSheetsRaw(ctx, fileID)
	if err != nil {
		return err
	}

	maxSheets := 12
	if len(sheets) < maxSheets {
		maxSheets = len(sheets)
	}

	yearFromFilename := extractYearFromFilename(file.Filename)

	for i := 0; i < maxSheets; i++ {
		sheet := sheets[i]

		// Filter by sheet names if provided
		if len(sheetNames) > 0 {
			found := false
			for _, name := range sheetNames {
				if name == sheet.SheetName {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		slog.Info("Processing accrual sheet from DB", "sheet", sheet.SheetName)

		rows, err := s.fileRepo.GetRowsRaw(ctx, sheet.ID)
		if err != nil {
			slog.Warn("Failed to get rows from DB", "error", err, "sheet", sheet.SheetName)
			continue
		}

		// Try to find year in content if not found in filename or as a cross-check
		year := yearFromFilename
		if year == 0 {
			year = extractYearFromContent(rows)
		}
		// Default to current year if still 0 (or maybe handle as error?)
		if year == 0 {
			year = 2024 // Fallback
			slog.Warn("Could not determine year, using fallback", "year", year)
		}

		// Find header row (usually index 0)
		var headerRow map[string]string
		for _, r := range rows {
			if r.RowIndex == 0 {
				if err := json.Unmarshal([]byte(r.RawCells), &headerRow); err != nil {
					slog.Error("Failed to unmarshal header row", "error", err)
				}
				break
			}
		}

		if headerRow == nil {
			slog.Warn("Header row not found", "sheet", sheet.SheetName)
			continue
		}

		// Build column map
		colMap := make(map[string][]int) // Name -> [Index1, Index2, ...]
		for k, v := range headerRow {
			v = strings.TrimSpace(v)
			idx, err := strconv.Atoi(k)
			if err != nil {
				continue
			}
			colMap[v] = append(colMap[v], idx)
		}

		// Sort indices for each column to ensure deterministic order (left-to-right)
		for _, indices := range colMap {
			sort.Ints(indices)
		}

		for _, rowRaw := range rows {
			if rowRaw.RowIndex == 0 {
				continue // Skip header
			}

			var cells map[string]string
			if err := json.Unmarshal([]byte(rowRaw.RawCells), &cells); err != nil {
				slog.Error("Failed to unmarshal row cells", "error", err, "rowID", rowRaw.ID)
				continue
			}

			if len(cells) < 2 {
				continue // Skip empty or invalid rows
			}

			record := &domain.AccrualRecord{
				FileID:          fileID,
				SheetName:       sheet.SheetName,
				ApartmentNumber: getCellValueByHeader(cells, colMap, "№ кв.", 0),
				OwnerName:       getCellValueByHeader(cells, colMap, "ПІБ", 0),
				PersonalAccount: getCellValueByHeader(cells, colMap, "Особ. рах", 0),
				Area:            parseFloat(getCellValueByHeader(cells, colMap, "Заг.площа", 0)),
				BenefitPercent:  parseFloat(getCellValueByHeader(cells, colMap, "Пільга %", 0)),
				BenefitArea:     parseFloat(getCellValueByHeader(cells, colMap, "Пільг. Площа", 0)),
				Tariff:          parseFloat(getCellValueByHeader(cells, colMap, "Тариф", 0)),
				Accrued:         parseFloat(getCellValueByHeader(cells, colMap, "100% нарах.", 0)),
				Benefits:        parseFloat(getCellValueByHeader(cells, colMap, "Пільгова сума", 0)),
				Subsidies:       parseFloat(getCellValueByHeader(cells, colMap, "сплачені суми пільг за реєстрами", 0)),
				Recalculation:   parseFloat(getCellValueByHeader(cells, colMap, "Коригування", 0)),
				TotalToPay:      parseFloat(getCellValueByHeader(cells, colMap, "До сплати", 0)),
				Payment:         parseFloat(getCellValueByHeader(cells, colMap, "Сплачено", 0)),
				DebtOpening:     parseFloat(getCellValueByHeader(cells, colMap, "Д-Т", 0)), // First occurrence
				CreditOpening:   parseFloat(getCellValueByHeader(cells, colMap, "К-Т", 0)), // First occurrence
				DebtClosing:     parseFloat(getCellValueByHeader(cells, colMap, "Д-Т", 1)), // Second occurrence
				CreditClosing:   parseFloat(getCellValueByHeader(cells, colMap, "К-Т", 1)), // Second occurrence
				Month:           i + 1,                                                     // Assuming sheet index corresponds to month (1-12)
				Year:            year,
			}

			if err := s.fileRepo.CreateAccrualRecord(ctx, record); err != nil {
				slog.Error("Failed to create accrual record", "error", err, "row", rowRaw.RowIndex)
			}
		}
	}

	return nil
}

func extractYearFromFilename(filename string) int {
	// Example: "нарахування23.xlsx" -> 2023
	// Example: "нарахування2023.xlsx" -> 2023
	// Simple heuristic: look for 4 digits or 2 digits at the end of the name part

	// Remove extension
	parts := strings.Split(filename, ".")
	if len(parts) > 0 {
		name := parts[0]

		// Look for 4 digits
		// We can iterate backwards
		runes := []rune(name)
		var digits []rune
		for i := len(runes) - 1; i >= 0; i-- {
			if runes[i] >= '0' && runes[i] <= '9' {
				digits = append([]rune{runes[i]}, digits...)
			} else if len(digits) > 0 {
				break // Stop if we found digits and then a non-digit
			}
		}

		if len(digits) == 4 {
			y, err := strconv.Atoi(string(digits))
			if err == nil && y > 2000 && y < 2100 {
				return y
			}
		} else if len(digits) == 2 {
			y, err := strconv.Atoi(string(digits))
			if err == nil {
				return 2000 + y
			}
		}
	}
	return 0
}

func extractYearFromContent(rows []domain.SheetRowRaw) int {
	// Look for pattern "YYYY року" or similar in the first few rows
	// Usually before the header
	for _, row := range rows {
		if row.RowIndex > 10 {
			break // Don't scan too far
		}

		var cells map[string]string
		if err := json.Unmarshal([]byte(row.RawCells), &cells); err != nil {
			continue
		}

		for _, val := range cells {
			// Simple check for 4 digits
			// Regex would be better but let's do simple scan
			words := strings.Fields(val)
			for _, word := range words {
				if len(word) == 4 {
					y, err := strconv.Atoi(word)
					if err == nil && y > 2000 && y < 2100 {
						return y
					}
				}
			}
		}
	}
	return 0
}

func getCellValueByHeader(cells map[string]string, colMap map[string][]int, header string, occurrence int) string {
	indices, ok := colMap[header]
	if !ok || occurrence >= len(indices) {
		return ""
	}
	idxStr := strconv.Itoa(indices[occurrence])
	return cells[idxStr]
}

func parseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.ReplaceAll(s, " ", "")
	// Handle cases like "1 234.56" -> "1234.56"
	// Also handle empty strings
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
