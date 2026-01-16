package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

func (s *ImportService) ProcessStatementFile(ctx context.Context, fileID int64, sheetNames []string) error {
	slog.Info("Processing statement file from database", "fileID", fileID)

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

		slog.Info("Processing statement sheet from DB", "sheet", sheet.SheetName)

		rows, err := s.fileRepo.GetRowsRaw(ctx, sheet.ID)
		if err != nil {
			slog.Warn("Failed to get rows from DB", "error", err, "sheet", sheet.SheetName)
			continue
		}

		if !isStatement311Sheet(rows) {
			slog.Info("Sheet does not look like Statement 311, skipping", "sheet", sheet.SheetName)
			continue
		}

		// Try to find year in content if not found in filename or as a cross-check
		year := yearFromFilename
		if year == 0 {
			year = extractYearFromContent(rows)
		}
		// Default to current year if still 0 (or maybe handle as error?)
		if year == 0 {
			year = time.Now().Year() // Fallback
			slog.Warn("Could not determine year, using fallback", "year", year)
		}

		// Find header row dynamically
		var headerRow map[string]string
		var headerRowIndex int = -1

		// Sort rows by index to ensure we scan in order
		sort.Slice(rows, func(i, j int) bool {
			return rows[i].RowIndex < rows[j].RowIndex
		})

		headers := newStatementHeaders()
		for _, r := range rows {
			// Limit search to first 20 rows to avoid false positives in data
			if r.RowIndex > 20 {
				break
			}

			var cells map[string]string
			if err := json.Unmarshal([]byte(r.RawCells), &cells); err != nil {
				continue
			}

			// Check if this row looks like a header
			// We look for specific columns

			foundKeywords := 0

			for _, v := range cells {
				vLower := strings.ToLower(strings.TrimSpace(v))
				if strings.Contains(vLower, headers.ID.lower) ||
					strings.Contains(vLower, headers.vendor.lower) ||
					strings.Contains(vLower, headers.date.lower) ||
					strings.Contains(vLower, headers.debitAcc311Amount.lower) {
					foundKeywords++
				}
			}

			// If we found at least 2 keywords, assume it's the header
			if foundKeywords >= 2 {
				headerRow = cells
				headerRowIndex = r.RowIndex
				slog.Info("Found header row", "index", r.RowIndex, "sheet", sheet.SheetName)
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

			// Normalize headers for robust matching
			vLower := strings.ToLower(v)
			key := v
			if strings.Contains(vLower, headers.vendor.lower) {
				key = headers.vendor.original
			} else if strings.Contains(vLower, headers.date.lower) {
				key = headers.date.original
			} else if strings.Contains(vLower, headers.debitAcc311Amount.lower) {
				key = headers.debitAcc311Amount.original
			} else if strings.Contains(vLower, headers.debitTurnover.lower) {
				key = headers.debitTurnover.original
			} else if strings.Contains(vLower, headers.acc313.lower) {
				key = headers.acc313.original
			} else if strings.Contains(vLower, headers.acc63.lower) {
				key = headers.acc63.original
			} else if strings.Contains(vLower, headers.acc641.lower) {
				key = headers.acc641.original
			} else if strings.Contains(vLower, headers.acc641_1.lower) {
				key = headers.acc641_1.original
			} else if strings.Contains(vLower, headers.acc651.lower) {
				key = headers.acc651.original
			} else if strings.Contains(vLower, headers.acc94.lower) {
				key = headers.acc94.original
			} else if strings.Contains(vLower, headers.creditTurnover.lower) {
				key = headers.creditTurnover.original
			}

			colMap[key] = append(colMap[key], idx)
		}

		slog.Info("Detected columns", "map", colMap)

		// Sort indices for each column to ensure deterministic order (left-to-right)
		for _, indices := range colMap {
			sort.Ints(indices)
		}

		for _, rowRaw := range rows {
			if rowRaw.RowIndex <= headerRowIndex {
				continue // Skip header and rows above it
			}

			var cells map[string]string
			if err := json.Unmarshal([]byte(rowRaw.RawCells), &cells); err != nil {
				slog.Error("Failed to unmarshal row cells", "error", err, "rowID", rowRaw.ID)
				continue
			}

			if len(cells) < 2 {
				continue // Skip empty or invalid rows
			}

			record := &domain.StatementRecord{
				ID:                    rowRaw.ID,
				FileID:                fileID,
				SheetName:             sheet.SheetName,
				SequenceNumber:        getCellValueByHeader(cells, colMap, "№пп", 0),
				Vendor:                getCellValueByHeader(cells, colMap, "Постачальник", 0),
				Date:                  getCellValueByHeader(cells, colMap, "Дата", 0),
				DebitAcc311Amount:     getCellValueByHeader(cells, colMap, "Дт рах. 311 Сума", 0),
				DebitTurnover:         getCellValueByHeader(cells, colMap, "Оборот по Дт", 0),
				Credit311ToDebit313:   getCellValueByHeader(cells, colMap, "Кт рах. 313 Сума", 0),
				Credit311ToDebit63:    getCellValueByHeader(cells, colMap, "Кт рах. 63 Сума", 0),
				Credit311ToDebit641:   getCellValueByHeader(cells, colMap, "Кт рах. 641 Сума", 0),
				Credit311ToDebit641_1: getCellValueByHeader(cells, colMap, "Кт рах. 641.1 Сума", 0),
				Credit311ToDebit651:   getCellValueByHeader(cells, colMap, "Кт рах. 651 Сума", 0),
				Credit311ToDebit94:    getCellValueByHeader(cells, colMap, "Кт рах. 94 Сума", 0),
				CreditTurnover:        getCellValueByHeader(cells, colMap, "Оборот по Кт", 0),
				Month:                 i + 1,
				Year:                  year,
				CreatedAt:             time.Now(),
			}

			if err := s.statementRepo.CreateStatementRecord(ctx, record); err != nil {
				slog.Error("Failed to create statement record", "error", err, "row", rowRaw.RowIndex)
			}
		}
	}
	return nil
}

func isStatement311Sheet(rows []domain.SheetRowRaw) bool {
	keywords := []string{"постачальник", "контрагент", "дата", "оборот по", "313", "63", "94", "рах.", "відомість", "311"}
	foundKeywords := make(map[string]bool)

	for _, row := range rows {
		if row.RowIndex > 20 {
			break
		}

		var cells map[string]string
		if err := json.Unmarshal([]byte(row.RawCells), &cells); err != nil {
			continue
		}

		for _, val := range cells {
			valLower := strings.ToLower(val)
			for _, kw := range keywords {
				if strings.Contains(valLower, kw) {
					foundKeywords[kw] = true
				}
			}
		}
	}

	// If we found at least 2 unique keywords, it's likely a 311 statement
	return len(foundKeywords) >= 2
}
