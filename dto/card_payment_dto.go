
package dto

const DefaultCardRedirectURL = "https://google.com"

// InitiateCardChargeRequest represents a direct card charge request.
type InitiateCardChargeRequest struct {
	Amount      interface{} `json:"amount" binding:"required"`
	Currency    string      `json:"currency" binding:"required"`
	CardNumber  string      `json:"card_number" binding:"required"`
	CVV         string      `json:"cvv" binding:"required"`
	ExpiryMonth int         `json:"expiry_month" binding:"required"`
	ExpiryYear  int         `json:"expiry_year" binding:"required"`
	Email       string      `json:"email" binding:"required,email"`
	TxRef       string      `json:"tx_ref" binding:"required"`
	FullName    string      `json:"fullname"`
	PhoneNumber string      `json:"phone_number"`
	RedirectURL string      `json:"redirect_url"`

	Authorization *CardAuthorizationRequest `json:"authorization,omitempty"`
}

// CardAuthorizationRequest represents PIN or AVS authorization.
type CardAuthorizationRequest struct {
	Mode    string `json:"mode"`
	Pin     int    `json:"pin,omitempty"`
	City    string `json:"city,omitempty"`
	Address string `json:"address,omitempty"`
	State   string `json:"state,omitempty"`
	Country string `json:"country,omitempty"`
	Zipcode string `json:"zipcode,omitempty"`
}

// ValidateCardOTPRequest represents OTP validation.
type ValidateCardOTPRequest struct {
	OTP   string `json:"otp" binding:"required"`
	FlwRef string `json:"flw_ref" binding:"required"`
	Type   string `json:"type,omitempty"`
}

// CardPaymentActionResponse is returned to the frontend.
type CardPaymentActionResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	RequiresAction string `json:"requires_action,omitempty"`
	AuthURL       string `json:"auth_url,omitempty"`
	FlwRef        string `json:"flw_ref,omitempty"`
	TransactionID int    `json:"transaction_id,omitempty"`
	RawStatus     string `json:"raw_status,omitempty"`
}

// FlutterwaveChargeResponse represents Flutterwave's charge response.
type FlutterwaveChargeResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`

	Data struct {
		ID                int    `json:"id"`
		TxRef             string `json:"tx_ref"`
		FlwRef            string `json:"flw_ref"`
		Status            string `json:"status"`
		Amount            float64 `json:"amount"`
		ChargedAmount     float64 `json:"charged_amount"`
		Currency          string `json:"currency"`
		ProcessorResponse string `json:"processor_response"`
		AuthURL           string `json:"auth_url"`
	} `json:"data"`

	Meta struct {
		Authorization struct {
			Mode     string   `json:"mode"`
			Fields   []string `json:"fields"`
			Redirect string   `json:"redirect"`
			Endpoint string   `json:"endpoint"`
		} `json:"authorization"`
	} `json:"meta"`
}

// FlutterwaveVerifyResponse represents transaction verification.
type FlutterwaveVerifyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`

	Data struct {
		ID            int     `json:"id"`
		TxRef         string  `json:"tx_ref"`
		FlwRef        string  `json:"flw_ref"`
		Status        string  `json:"status"`
		Amount        float64 `json:"amount"`
		ChargedAmount float64 `json:"charged_amount"`
		Currency      string  `json:"currency"`
		PaymentType   string  `json:"payment_type"`
		CreatedAt     string  `json:"created_at"`

		Customer struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"customer"`
	} `json:"data"`
}
