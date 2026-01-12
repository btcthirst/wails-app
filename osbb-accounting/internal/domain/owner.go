package domain

type Owner struct {
	ID             int64    `json:"id"`
	FullName       string   `json:"full_name"`
	LastName       string   `json:"last_name"`
	FirstName      string   `json:"first_name"`
	MiddleName     string   `json:"middle_name"`
	Phone          string   `json:"phone"`
	Passport       string   `json:"passport"`
	AdditionalData string   `json:"additional_data"`
	Accounts       []string `json:"accounts"` // List of personal accounts linked to this owner
}
