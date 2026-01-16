package service

import "strings"

type twoCase struct {
	original string
	lower    string
}

func headerItemToTwoCase(item string) twoCase {
	return twoCase{
		original: item,
		lower:    strings.ToLower(item),
	}
}

type statementHeaders struct {
	ID                twoCase
	vendor            twoCase
	date              twoCase
	debitAcc311Amount twoCase
	debitTurnover     twoCase
	acc313            twoCase
	acc63             twoCase
	acc641            twoCase
	acc641_1          twoCase
	acc651            twoCase
	acc94             twoCase
	creditTurnover    twoCase
}

func newStatementHeaders() statementHeaders {
	return statementHeaders{
		ID:                headerItemToTwoCase("№пп"),
		vendor:            headerItemToTwoCase("Постачальник"),
		date:              headerItemToTwoCase("Дата"),
		debitAcc311Amount: headerItemToTwoCase("Дт рах. 311 Сума"),
		debitTurnover:     headerItemToTwoCase("Оборот по Дт"),
		acc313:            headerItemToTwoCase("Кт рах. 313 Сума"),
		acc63:             headerItemToTwoCase("Кт рах. 63 Сума"),
		acc641:            headerItemToTwoCase("Кт рах. 641 Сума"),
		acc641_1:          headerItemToTwoCase("Кт рах. 641.1 Сума"),
		acc651:            headerItemToTwoCase("Кт рах. 651 Сума"),
		acc94:             headerItemToTwoCase("Кт рах. 94 Сума"),
		creditTurnover:    headerItemToTwoCase("Оборот по Кт"),
	}
}
