package familyquest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	baseURL    string
	httpClient HTTPClient
}

type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return http.StatusText(e.StatusCode)
}

func IsUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized
}

func NewClient(baseURL string, httpClient HTTPClient) *Client {
	return &Client{baseURL: baseURL, httpClient: httpClient}
}

func (c *Client) Login(ctx context.Context, request LoginRequest) (LoginResult, error) {
	return do[LoginResult](c, ctx, http.MethodPost, "/api/v1/auth/login", "", request)
}

func (c *Client) GetFamily(ctx context.Context, token string) (Family, error) {
	return do[Family](c, ctx, http.MethodGet, "/api/v1/family", token, nil)
}

func (c *Client) ListFamilyMembers(ctx context.Context, token string) ([]FamilyMember, error) {
	result, err := do[struct {
		Items []FamilyMember `json:"items"`
	}](c, ctx, http.MethodGet, "/api/v1/family/members", token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) CreateFamilyMember(
	ctx context.Context,
	token string,
	request CreateFamilyMemberRequest,
) (FamilyMember, error) {
	return do[FamilyMember](c, ctx, http.MethodPost, "/api/v1/family/members", token, request)
}

func (c *Client) ListTasks(ctx context.Context, token string) ([]Task, error) {
	result, err := do[struct {
		Items []Task `json:"items"`
	}](c, ctx, http.MethodGet, "/api/v1/tasks", token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) CreateTask(ctx context.Context, token string, request CreateTaskRequest) (Task, error) {
	return do[Task](c, ctx, http.MethodPost, "/api/v1/task/add", token, request)
}

func (c *Client) ListSeasons(ctx context.Context, token string) ([]Season, error) {
	result, err := do[struct {
		Items []Season `json:"items"`
	}](c, ctx, http.MethodGet, "/api/v1/seasons", token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) GetSeason(ctx context.Context, token string, seasonID string) (SeasonDetail, error) {
	return do[SeasonDetail](c, ctx, http.MethodGet, "/api/v1/seasons/"+url.PathEscape(seasonID), token, nil)
}

func (c *Client) CreateSeason(ctx context.Context, token string, request CreateSeasonRequest) (Season, error) {
	return do[Season](c, ctx, http.MethodPost, "/api/v1/seasons", token, request)
}

func (c *Client) AddSeasonTask(
	ctx context.Context,
	token string,
	seasonID string,
	request AddSeasonTaskRequest,
) (SeasonTask, error) {
	path := "/api/v1/seasons/" + url.PathEscape(seasonID) + "/tasks"
	return do[SeasonTask](c, ctx, http.MethodPost, path, token, request)
}

func (c *Client) ActivateSeason(ctx context.Context, token string, seasonID string) (Season, error) {
	path := "/api/v1/seasons/" + url.PathEscape(seasonID) + "/activate"
	return do[Season](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) CompleteSeason(ctx context.Context, token string, seasonID string) (Season, error) {
	path := "/api/v1/seasons/" + url.PathEscape(seasonID) + "/complete"
	return do[Season](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) GetSeasonResults(ctx context.Context, token string, seasonID string) ([]SeasonResult, error) {
	path := "/api/v1/seasons/" + url.PathEscape(seasonID) + "/results"
	result, err := do[struct {
		Items []SeasonResult `json:"items"`
	}](c, ctx, http.MethodGet, path, token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) ListCompletions(
	ctx context.Context,
	token string,
	seasonID string,
	status string,
) ([]TaskCompletion, error) {
	path := "/api/v1/seasons/" + url.PathEscape(seasonID) + "/completions"
	if status != "" {
		path += "?status=" + url.QueryEscape(status)
	}

	result, err := do[struct {
		Items []TaskCompletion `json:"items"`
	}](c, ctx, http.MethodGet, path, token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) SubmitCompletion(
	ctx context.Context,
	token string,
	seasonTaskID string,
	request SubmitRequest,
) (TaskCompletion, error) {
	path := "/api/v1/season-tasks/" + url.PathEscape(seasonTaskID) + "/submit"
	return do[TaskCompletion](c, ctx, http.MethodPost, path, token, request)
}

func (c *Client) ApproveCompletion(ctx context.Context, token string, completionID string) (TaskCompletion, error) {
	path := "/api/v1/task-completions/" + url.PathEscape(completionID) + "/approve"
	return do[TaskCompletion](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) RejectCompletion(
	ctx context.Context,
	token string,
	completionID string,
	request RejectRequest,
) (TaskCompletion, error) {
	path := "/api/v1/task-completions/" + url.PathEscape(completionID) + "/reject"
	return do[TaskCompletion](c, ctx, http.MethodPost, path, token, request)
}

func (c *Client) GetWallet(ctx context.Context, token string) (Wallet, error) {
	return do[Wallet](c, ctx, http.MethodGet, "/api/v1/wallet", token, nil)
}

func (c *Client) ListShopProducts(ctx context.Context, token string) ([]ShopProduct, error) {
	result, err := do[struct {
		Items []ShopProduct `json:"items"`
	}](c, ctx, http.MethodGet, "/api/v1/shop/products", token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) CreateShopProduct(
	ctx context.Context,
	token string,
	request CreateShopProductRequest,
) (ShopProduct, error) {
	return do[ShopProduct](c, ctx, http.MethodPost, "/api/v1/shop/products", token, request)
}

func (c *Client) CreatePurchase(ctx context.Context, token string, productID string) (Purchase, error) {
	path := "/api/v1/shop/products/" + url.PathEscape(productID) + "/purchase"
	return do[Purchase](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) ListPurchases(ctx context.Context, token string) ([]Purchase, error) {
	result, err := do[struct {
		Items []Purchase `json:"items"`
	}](c, ctx, http.MethodGet, "/api/v1/shop/purchases", token, nil)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *Client) ProcessPurchase(ctx context.Context, token string, purchaseID string) (Purchase, error) {
	path := "/api/v1/shop/purchases/" + url.PathEscape(purchaseID) + "/processing"
	return do[Purchase](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) CompletePurchase(ctx context.Context, token string, purchaseID string) (Purchase, error) {
	path := "/api/v1/shop/purchases/" + url.PathEscape(purchaseID) + "/complete"
	return do[Purchase](c, ctx, http.MethodPost, path, token, nil)
}

func (c *Client) CancelPurchase(ctx context.Context, token string, purchaseID string) (Purchase, error) {
	path := "/api/v1/shop/purchases/" + url.PathEscape(purchaseID) + "/cancel"
	return do[Purchase](c, ctx, http.MethodPost, path, token, nil)
}

func do[T any](
	c *Client,
	ctx context.Context,
	method string,
	path string,
	token string,
	body any,
) (T, error) {
	var result T

	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return result, fmt.Errorf("can't marshal request: %w", err)
		}
		requestBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, requestBody)
	if err != nil {
		return result, fmt.Errorf("can't create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("can't perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return result, decodeAPIError(resp)
	}

	var envelope struct {
		Data T `json:"data"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return result, fmt.Errorf("can't decode response: %w", err)
	}

	return envelope.Data, nil
}

func decodeAPIError(resp *http.Response) error {
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return &APIError{StatusCode: resp.StatusCode, Message: http.StatusText(resp.StatusCode)}
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Code:       envelope.Error.Code,
		Message:    envelope.Error.Message,
	}
}
