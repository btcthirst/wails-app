package service

import (
	"context"
	"testing"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/btcthirst/osbb-accounting/internal/repository"
)

type mockFileRepository struct {
	repository.FileRepository
	file   *domain.ImportedFileRaw
	sheets []domain.FileSheetRaw
	rows   []domain.SheetRowRaw
}

func (m *mockFileRepository) GetFileRaw(ctx context.Context, id int64) (*domain.ImportedFileRaw, error) {
	return m.file, nil
}

func (m *mockFileRepository) GetSheetsRaw(ctx context.Context, fileID int64) ([]domain.FileSheetRaw, error) {
	return m.sheets, nil
}

func (m *mockFileRepository) GetRowsRaw(ctx context.Context, sheetID int64) ([]domain.SheetRowRaw, error) {
	return m.rows, nil
}

type mockStatementRepository struct {
	repository.StatementRepository
	records []*domain.StatementRecord
}

func (m *mockStatementRepository) CreateStatementRecord(ctx context.Context, record *domain.StatementRecord) error {
	m.records = append(m.records, record)
	return nil
}

func TestProcessStatementFile(t *testing.T) {
	fileRepo := &mockFileRepository{
		file: &domain.ImportedFileRaw{Filename: "statement_2023.xlsx"},
		sheets: []domain.FileSheetRaw{
			{ID: 1, SheetName: "Sheet1"},
		},
		rows: []domain.SheetRowRaw{
			{
				RowIndex: 0,
				RawCells: `{"0":"№пп", "1":"Постачальник", "2":"Дата", "3":"Дт рах. 311 Сума", "4":"Оборот по Дт", "5":"Кт рах. 313 Сума", "6":"Кт рах. 63 Сума", "7":"Кт рах. 641 Сума", "8":"Кт рах. 641.1 Сума", "9":"Кт рах. 651 Сума", "10":"Кт рах. 94 Сума", "11":"Оборот по Кт"}`,
			},
			{
				RowIndex: 1,
				RawCells: `{"0":"1", "1":"Vendor A", "2":"01.01.2023", "3":"100.00", "4":"100.00", "5":"10.00", "6":"20.00", "7":"30.00", "8":"40.00", "9":"50.00", "10":"60.00", "11":"210.00"}`,
			},
		},
	}

	statementRepo := &mockStatementRepository{}
	service := &ImportService{
		fileRepo:      fileRepo,
		statementRepo: statementRepo,
	}

	err := service.ProcessStatementFile(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("ProcessStatementFile failed: %v", err)
	}

	if len(statementRepo.records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(statementRepo.records))
	}

	rec := statementRepo.records[0]
	if rec.Vendor != "Vendor A" {
		t.Errorf("Expected Vendor A, got %s", rec.Vendor)
	}
	if rec.Credit311ToDebit313 != "10.00" {
		t.Errorf("Expected 10.00 for 313, got %s", rec.Credit311ToDebit313)
	}
	if rec.Credit311ToDebit63 != "20.00" {
		t.Errorf("Expected 20.00 for 63, got %s", rec.Credit311ToDebit63)
	}
	if rec.Credit311ToDebit641 != "30.00" {
		t.Errorf("Expected 30.00 for 641, got %s", rec.Credit311ToDebit641)
	}
	if rec.Credit311ToDebit641_1 != "40.00" {
		t.Errorf("Expected 40.00 for 641.1, got %s", rec.Credit311ToDebit641_1)
	}
	if rec.Credit311ToDebit651 != "50.00" {
		t.Errorf("Expected 50.00 for 651, got %s", rec.Credit311ToDebit651)
	}
	if rec.Credit311ToDebit94 != "60.00" {
		t.Errorf("Expected 60.00 for 94, got %s", rec.Credit311ToDebit94)
	}
}
