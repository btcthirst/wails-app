package domain

import "time"

type StatementRecord struct {
	ID        int64  `json:"id"`         // Унікальний ідентифікатор
	FileID    int64  `json:"file_id"`    // ID файлу
	SheetName string `json:"sheet_name"` // Назва листа (місяць)

	SequenceNumber        string `json:"sequence_number"`           // Номер послідовності
	Vendor                string `json:"vendor"`                    // Постачальник
	Date                  string `json:"date"`                      // Дата
	DebitAcc311Amount     string `json:"debit_acc311_amount"`       // Дт рах. 311 Сума
	DebitTurnover         string `json:"debit_turnover"`            // Оборот по Дт
	Credit311ToDebit313   string `json:"credit_311_to_debit_313"`   // Кт рах. 313 Сума
	Credit311ToDebit63    string `json:"credit_311_to_debit_63"`    // Кт рах. 63 Сума
	Credit311ToDebit641   string `json:"credit_311_to_debit_641"`   // Кт рах. 641 Сума
	Credit311ToDebit641_1 string `json:"credit_311_to_debit_641_1"` // Кт рах. 641 Сума
	Credit311ToDebit651   string `json:"credit_311_to_debit_651"`   // Кт рах. 651 Сума
	Credit311ToDebit94    string `json:"credit_311_to_debit_94"`    // Кт рах. 94 Сума
	CreditTurnover        string `json:"credit_turnover"`           // Оборот по Кт

	Month     int       `json:"month"`      // Місяць (число)
	Year      int       `json:"year"`       // Рік
	CreatedAt time.Time `json:"created_at"` // Дата створення запису
}
