package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"vyshbuild/internal/web"
)

type Client struct {
	Name string
	URL  string
	HTTP *http.Client
}

func New(name, url string, timeout time.Duration) Client {
	return Client{name, url, &http.Client{Timeout: timeout}}
}

func (c Client) failure(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &web.Problem{Status: 504, Code: c.Name + "_timeout", Message: "Истекло время ожидания сервиса " + c.Name}
	}
	return &web.Problem{Status: 503, Code: c.Name + "_unavailable", Message: "Недоступен сервис " + c.Name}
}

func (c Client) Do(ctx context.Context, method, path string, body io.Reader, target any) error {
	return c.send(ctx, method, path, body, "application/octet-stream", target)
}

func (c Client) send(ctx context.Context, method, path string, body io.Reader, contentType string, target any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return c.failure(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var problem web.Problem
		if resp.StatusCode != 500 && json.NewDecoder(resp.Body).Decode(&problem) == nil && problem.Code != "" {
			problem.Status = resp.StatusCode
			return &problem
		}
		return c.failure(nil)
	}
	if out, ok := target.(*[]byte); ok {
		*out, err = io.ReadAll(io.LimitReader(resp.Body, MaxFile+1))
		if len(*out) > MaxFile {
			return c.failure(nil)
		}
	} else {
		err = json.NewDecoder(resp.Body).Decode(target)
	}
	if err != nil {
		return c.failure(err)
	}
	return nil
}

func (c Client) Post(ctx context.Context, path string, data, target any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.send(ctx, "POST", path, bytes.NewReader(body), "application/json", target)
}

const MaxFile = 10 << 20
