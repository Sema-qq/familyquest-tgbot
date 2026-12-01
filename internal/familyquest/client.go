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
