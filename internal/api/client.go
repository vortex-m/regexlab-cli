package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/vortex-m/regexlab-cli/internal/auth"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

func NewClient(baseURL string) *Client {

	token, _ := auth.LoadToken()

	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Do(
	method string,
	path string,
	body interface{},
	result interface{},
) error {

	var requestBody *bytes.Reader

	if body != nil {

		data, err := json.Marshal(body)

		if err != nil {
			return fmt.Errorf(
				"failed to encode request: %w",
				err,
			)
		}

		requestBody = bytes.NewReader(data)

	} else {
		requestBody = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(
		method,
		c.BaseURL+path,
		requestBody,
	)

	if err != nil {
		return fmt.Errorf(
			"failed to create request: %w",
			err,
		)
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	if c.Token != "" {
		req.Header.Set(
			"Authorization",
			"Bearer "+c.Token,
		)
	}

	resp, err := c.HTTPClient.Do(req)

	if err != nil {
		return fmt.Errorf(
			"request failed: %w",
			err,
		)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 ||
		resp.StatusCode >= 300 {

		var errorResponse map[string]interface{}

		if err := json.NewDecoder(resp.Body).
			Decode(&errorResponse); err == nil {

			return fmt.Errorf(
				"API request failed (%d): %v",
				resp.StatusCode,
				errorResponse,
			)
		}

		return fmt.Errorf(
			"API request failed with status %d",
			resp.StatusCode,
		)
	}

	if result == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).
		Decode(result); err != nil {

		return fmt.Errorf(
			"failed to decode response: %w",
			err,
		)
	}

	return nil
}

func (c *Client) SetToken(token string) {
	c.Token = token
}
