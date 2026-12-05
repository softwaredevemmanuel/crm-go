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
)

var (
	ErrBeneficiaryNotFound = errors.New("beneficiary not found")
	ErrFlutterwaveAPI      = errors.New("flutterwave API error")
	ErrMissingSecretKey    = errors.New("FLUTTERWAVE_SECRET_KEY is not set")
)

const flwBaseURL = "https://api.flutterwave.com/v3"

type BeneficiaryService struct {
	HTTPClient *http.Client
	SecretKey  string
}

func NewBeneficiaryService() *BeneficiaryService {
	return &BeneficiaryService{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		SecretKey:  os.Getenv("FLUTTERWAVE_SECRET_KEY"),
	}
}

// doRequest is the single HTTP helper used by all methods.
// It enforces the auth header and translates Flutterwave errors.
func (s *BeneficiaryService) doRequest(method, path string, body interface{}, out interface{}) error {
	if s.SecretKey == "" {
		return ErrMissingSecretKey
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewBuffer(b)
	}

	req, err := http.NewRequest(method, flwBaseURL+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.SecretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFlutterwaveAPI, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusNotFound {
		return ErrBeneficiaryNotFound
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%w: status=%d body=%s", ErrFlutterwaveAPI, resp.StatusCode, string(respBytes))
	}

	return json.Unmarshal(respBytes, out)
}

// ---------- Create ----------
func (s *BeneficiaryService) Create(req dto.CreateBeneficiaryRequest) (*dto.BeneficiarySingleResponse, error) {
	var flwResp dto.BeneficiarySingleResponse
	if err := s.doRequest("POST", "/beneficiaries", req, &flwResp); err != nil {
		return nil, err
	}
	return &flwResp, nil
}

// ---------- List ----------
func (s *BeneficiaryService) List(q dto.ListBeneficiariesQuery) (*dto.BeneficiaryListResponse, error) {
	var flwResp dto.BeneficiaryListResponse
	path := fmt.Sprintf("/beneficiaries?page=%d", q.Page)
	if err := s.doRequest("GET", path, nil, &flwResp); err != nil {
		return nil, err
	}
	return &flwResp, nil
}

// ---------- Get ----------
func (s *BeneficiaryService) GetByID(id int) (*dto.BeneficiarySingleResponse, error) {
	var flwResp dto.BeneficiarySingleResponse
	path := fmt.Sprintf("/beneficiaries/%d", id)
	if err := s.doRequest("GET", path, nil, &flwResp); err != nil {
		return nil, err
	}
	return &flwResp, nil
}

// ---------- Delete ----------
func (s *BeneficiaryService) Delete(id int) (*dto.BeneficiaryDeleteResponse, error) {
	var flwResp dto.BeneficiaryDeleteResponse
	path := fmt.Sprintf("/beneficiaries/%d", id)
	if err := s.doRequest("DELETE", path, nil, &flwResp); err != nil {
		return nil, err
	}
	return &flwResp, nil
}