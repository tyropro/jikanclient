package main

// Reference: https://docs.api.jikan.moe/

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"time"
)

// const BASE_URL = "https://api.jikan.moe/v4/"

type Client struct {
	http    *http.Client
	baseURL string
}

type APIError struct {
	Status  int
	Message string
}

func New() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.jikan.moe/v4",
	}
}

// func (c *Client) endpoint(path string, params url.Values) (string, error) {
// 	u, err := url.Parse(c.baseURL)
// 	if err != nil {
// 		return "", err
// 	}

// 	u.Path = path
// 	u.RawQuery = params.Encode()

// 	return u.String(), nil
// }

func (c *Client) get(url_path string, params url.Values, out any) error {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}

	u.Path = path.Join(u.Path, url_path)
	u.RawQuery = params.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return decodeAPIError(resp)
	}

	return json.NewDecoder(resp.Body).Decode(out)
}

func decodeAPIError(resp *http.Response) error {
	var e struct {
		Message string `json:"message"`
	}

	_ = json.NewDecoder(resp.Body).Decode(&e)

	if e.Message == "" {
		e.Message = resp.Status
	}

	return &APIError{
		Status:  resp.StatusCode,
		Message: e.Message,
	}
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jikan API error: %d", e.Status)
}
