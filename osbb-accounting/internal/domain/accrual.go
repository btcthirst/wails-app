package domain

import "time"

// AccrualRecord представляє один рядок даних про нарахування з Excel файлу.
type AccrualRecord struct {
	ID              int64     `json:"id"`               // Унікальний ідентифікатор
	FileID          int64     `json:"file_id"`          // ID файлу
	SheetName       string    `json:"sheet_name"`       // Назва листа (місяць)
	ApartmentNumber string    `json:"apartment_number"` // Номер квартири
	OwnerName       string    `json:"owner_name"`       // ПІБ власника
	PersonalAccount string    `json:"personal_account"` // Особ. рах
	Area            float64   `json:"area"`             // Площа
	BenefitPercent  float64   `json:"benefit_percent"`  // Пільга %
	BenefitArea     float64   `json:"benefit_area"`     // Пільг. Площа
	Tariff          float64   `json:"tariff"`           // Тариф
	Accrued         float64   `json:"accrued"`          // Нараховано
	Benefits        float64   `json:"benefits"`         // Пільги
	Subsidies       float64   `json:"subsidies"`        // Субсидії
	Recalculation   float64   `json:"recalculation"`    // Перерахунок
	TotalToPay      float64   `json:"total_to_pay"`     // Разом до сплати
	Payment         float64   `json:"payment"`          // Оплата
	DebtOpening     float64   `json:"debt_opening"`     // Борг на початок
	CreditOpening   float64   `json:"credit_opening"`   // Переплата на початок (Кредит)
	DebtClosing     float64   `json:"debt_closing"`     // Борг на кінець
	CreditClosing   float64   `json:"credit_closing"`   // Переплата на кінець (Кредит)
	Month           int       `json:"month"`            // Місяць (число)
	Year            int       `json:"year"`             // Рік
	CreatedAt       time.Time `json:"created_at"`       // Дата створення запису
}
