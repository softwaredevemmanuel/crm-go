package dto

import "time"

// ============================================================
// Create
// ============================================================
type CreateBeneficiaryRequest struct {
	AccountBank     string `json:"account_bank" binding:"required"`     // e.g. "044"
	AccountNumber   string `json:"account_number" binding:"required"`   // e.g. "0690000032"
	BeneficiaryName string `json:"beneficiary_name" binding:"required"` // e.g. "Flutterwave Developers"
	Currency        string `json:"currency" binding:"omitempty"`        // e.g. "NGN"
	BankName        string `json:"bank_name" binding:"omitempty"`       // e.g. "ACCESS BANK NIGERIA"
}

// ============================================================
// Responses (mirror Flutterwave's shape)
// ============================================================
type BeneficiaryData struct {
	ID            int       `json:"id"`
	AccountNumber string    `json:"account_number"`
	BankCode      string    `json:"bank_code"`
	FullName      string    `json:"full_name"`
	BankName      string    `json:"bank_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type BeneficiarySingleResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Data    BeneficiaryData `json:"data"`
}

type PageInfo struct {
	Total       int `json:"total"`
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
}

type BeneficiaryListMeta struct {
	PageInfo PageInfo `json:"page_info"`
}

type BeneficiaryListResponse struct {
	Status  string              `json:"status"`
	Message string              `json:"message"`
	Meta    BeneficiaryListMeta `json:"meta"`
	Data    []BeneficiaryData   `json:"data"`
}

type BeneficiaryDeleteResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

// ============================================================
// Query
// ============================================================
type ListBeneficiariesQuery struct {
	Page int `form:"page,default=1" binding:"min=1"`
}