
package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"crm-go/dto"
	"crm-go/utils"
)

var (
	ErrCardChargeFailed = errors.New("card charge failed")
	ErrFlutterwaveAPI   = errors.New("flutterwave API error")
	ErrMissingSecretKey = errors.New("FLUTTERWAVE_SECRET_KEY is not set")
	ErrMissingEncryptionKey = errors.New("FLUTTERWAVE_ENCRYPTION_KEY is not set")
)

const flwBaseURL = "https://api.flutterwave.com/v3"

type CardPaymentService struct {
	HTTPClient    *http.Client
	SecretKey     string
	EncryptionKey string
}

func NewCardPaymentService() *CardPaymentService {
	return &CardPaymentService{
		HTTPClient: &http.Client{
			Timeout: 35 * time.Second,
		},
		SecretKey:     os.Getenv("FLUTTERWAVE_SECRET_KEY"),
		EncryptionKey: os.Getenv("FLUTTERWAVE_ENCRYPTION_KEY"),
	}
}

// doRequest handles all Flutterwave HTTP requests.
func (s *CardPaymentService) doRequest(
	method string,
	path string,
	body interface{},
	out interface{},
) error {

	if s.SecretKey == "" {
		return ErrMissingSecretKey
	}

	client := s.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 35 * time.Second}
	}

	var reqBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}

		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(
		method,
		flwBaseURL+path,
		reqBody,
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.SecretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFlutterwaveAPI, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read Flutterwave response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"%w: HTTP %d: %s",
			ErrFlutterwaveAPI,
			resp.StatusCode,
			string(respBytes),
		)
	}

	if out == nil {
		return nil
	}

	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("decode Flutterwave response: %w", err)
	}

	return nil
}

// InitiateCharge initiates a direct card payment.
func (s *CardPaymentService) InitiateCharge(
	req dto.InitiateCardChargeRequest,
) (*dto.CardPaymentActionResponse, error) {

	if s.EncryptionKey == "" {
		return nil, ErrMissingEncryptionKey
	}

	if req.TxRef == "" {
		return nil, errors.New("transaction reference is required")
	}

	if req.Email == "" {
		return nil, errors.New("customer email is required")
	}

	payload := map[string]interface{}{
		"amount":       req.Amount,
		"currency":     req.Currency,
		"card_number":  req.CardNumber,
		"cvv":          req.CVV,
		"expiry_month": req.ExpiryMonth,
		"expiry_year":  req.ExpiryYear,
		"email":        req.Email,
		"tx_ref":       req.TxRef,
		"fullname":     req.FullName,
		"phone_number": req.PhoneNumber,
	}

	if req.RedirectURL != "" {
		payload["redirect_url"] = "https://hr-app-ecru-nine.vercel.app/admin/client/invoices/ee9378e5-76a8-46f9-91c7-e644eb3956eb/payment-callback"
	}

	// Add authorization details when required.
	if req.Authorization != nil {
		auth := req.Authorization

		authMap := map[string]interface{}{
			"mode": auth.Mode,
		}

		switch auth.Mode {
		case "pin":
			if auth.Pin <= 0 {
				return nil, errors.New("card PIN is required")
			}
			authMap["pin"] = auth.Pin

		case "avs_noauth":
			authMap["city"] = auth.City
			authMap["address"] = auth.Address
			authMap["state"] = auth.State
			authMap["country"] = auth.Country
			authMap["zipcode"] = auth.Zipcode

		default:
			return nil, fmt.Errorf(
				"unsupported card authorization mode: %s",
				auth.Mode,
			)
		}

		payload["authorization"] = authMap
	}

	// Serialize payload.
	plainJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal card payload: %w", err)
	}

	// Encrypt using Flutterwave 3DES encryption.
	encrypted, err := utils.Flutterwave3DESEncryptECB(
		s.EncryptionKey,
		plainJSON,
	)
	if err != nil {
		return nil, fmt.Errorf("card encryption failed: %w", err)
	}

	// Flutterwave expects the encrypted payload in client.
	wrapped := map[string]string{
		"client": encrypted,
	}

	var flwResp dto.FlutterwaveChargeResponse

	err = s.doRequest(
		http.MethodPost,
		"/charges?type=card",
		wrapped,
		&flwResp,
	)
	if err != nil {
		return nil, err
	}

	if flwResp.Status != "success" {
		return &dto.CardPaymentActionResponse{
			Success:  false,
			Message:  flwResp.Message,
			RawStatus: flwResp.Status,
		}, nil
	}

	return s.mapChargeResponse(&flwResp), nil
}

// mapChargeResponse maps Flutterwave's response to the frontend response.
func (s *CardPaymentService) mapChargeResponse(
	flw *dto.FlutterwaveChargeResponse,
) *dto.CardPaymentActionResponse {

	resp := &dto.CardPaymentActionResponse{
		FlwRef:        flw.Data.FlwRef,
		TransactionID: flw.Data.ID,
		RawStatus:     flw.Data.Status,
	}

	auth := flw.Meta.Authorization

	// Check authorization requirements.
	switch auth.Mode {

	case "pin":
		resp.Success = false
		resp.RequiresAction = "pin"
		resp.Message = "Card requires PIN authorization"
		return resp

	case "avs_noauth":
		resp.Success = false
		resp.RequiresAction = "avs"
		resp.Message = "Card requires billing address verification"
		return resp

	case "redirect":
		resp.Success = false
		resp.RequiresAction = "redirect"
		resp.AuthURL = auth.Redirect
		resp.Message = "Redirect customer to complete 3DS authentication"
		return resp

	case "otp":
		resp.Success = false
		resp.RequiresAction = "otp"
		resp.Message = flw.Data.ProcessorResponse

		if resp.Message == "" {
			resp.Message = "OTP required to complete payment"
		}

		return resp
	}

	// Handle transaction status.
	switch flw.Data.Status {

	case "successful":
		resp.Success = true
		resp.Message = "Card charged successfully. Verify transaction to confirm."

	case "pending":
		resp.Success = false
		resp.Message = "Payment is pending authorization"

	case "failed":
		resp.Success = false
		resp.Message = flw.Data.ProcessorResponse

		if resp.Message == "" {
			resp.Message = "Card charge failed"
		}

	default:
		resp.Success = false
		resp.Message = fmt.Sprintf(
			"Unexpected charge status: %s",
			flw.Data.Status,
		)
	}

	return resp
}

// ValidateCharge validates a pending card transaction using OTP.
func (s *CardPaymentService) ValidateCharge(
	req dto.ValidateCardOTPRequest,
) (*dto.CardPaymentActionResponse, error) {

	if req.OTP == "" {
		return nil, errors.New("OTP is required")
	}

	if req.FlwRef == "" {
		return nil, errors.New("Flutterwave reference is required")
	}

	payload := map[string]interface{}{
		"otp":     req.OTP,
		"flw_ref": req.FlwRef,
		"type":    "card",
	}

	var flwResp dto.FlutterwaveChargeResponse

	if err := s.doRequest(
		http.MethodPost,
		"/validate-charge",
		payload,
		&flwResp,
	); err != nil {
		return nil, err
	}

	if flwResp.Status != "success" {
		return &dto.CardPaymentActionResponse{
			Success:  false,
			FlwRef:   req.FlwRef,
			Message:  flwResp.Message,
			RawStatus: flwResp.Status,
		}, nil
	}

	resp := &dto.CardPaymentActionResponse{
		FlwRef:        flwResp.Data.FlwRef,
		TransactionID: flwResp.Data.ID,
		RawStatus:     flwResp.Data.Status,
	}

	if resp.FlwRef == "" {
		resp.FlwRef = req.FlwRef
	}

	switch flwResp.Data.Status {

	case "successful":
		resp.Success = true
		resp.Message = "Charge validated successfully. Verify transaction to confirm."

	case "pending":
		resp.Success = false
		resp.Message = "Payment is still pending"

	case "failed":
		resp.Success = false
		resp.Message = flwResp.Data.ProcessorResponse

		if resp.Message == "" {
			resp.Message = "Card validation failed"
		}

	default:
		resp.Success = false
		resp.Message = fmt.Sprintf(
			"Unexpected validation status: %s",
			flwResp.Data.Status,
		)
	}

	return resp, nil
}

// VerifyTransaction verifies a Flutterwave transaction.
func (s *CardPaymentService) VerifyTransaction(
	transactionID int,
) (*dto.FlutterwaveVerifyResponse, error) {

	if transactionID <= 0 {
		return nil, errors.New("invalid Flutterwave transaction ID")
	}

	var flwResp dto.FlutterwaveVerifyResponse

	path := fmt.Sprintf(
		"/transactions/%d/verify",
		transactionID,
	)

	if err := s.doRequest(
		http.MethodGet,
		path,
		nil,
		&flwResp,
	); err != nil {
		return nil, err
	}

	return &flwResp, nil
}
