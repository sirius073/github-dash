package github

import (
	"errors"
	"io"
	"net/http"
)

const baseURL = "http://api.github.com/users/"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

func (c *Client) get(url string) ([]byte, error) {
	resp, err := c.httpClient.Get(url)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == 400 {
		return nil, errors.New("user not found")
	}

	if resp.StatusCode != 200 {
		return nil, errors.New("unexpected status code")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}
