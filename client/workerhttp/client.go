package workerhttp

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-resty/resty/v2"
	"net"
	"net/http"
	"time"
)

type WorkerClient struct {
	client *resty.Client
}

func NewWorkerClient() (*WorkerClient, error) {
	client := resty.New()
	client.
		SetRetryCount(3).
		SetRetryWaitTime(5 * time.Second).
		SetRetryMaxWaitTime(20 * time.Second).
		SetRetryAfter(func(client *resty.Client, resp *resty.Response) (time.Duration, error) {
			return 0, errors.New("quota exceeded")
		}).
		AddRetryCondition(
			func(r *resty.Response, err error) bool {
				return r.StatusCode() == http.StatusTooManyRequests
			},
		)

	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	client.SetTransport(&http.Transport{
		DialContext:           dialer.DialContext,
		IdleConnTimeout:       10 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxConnsPerHost:       512,
		MaxIdleConnsPerHost:   512,
		MaxIdleConns:          512,
	})
	return &WorkerClient{client: client}, nil
}

func (c *WorkerClient) PutObject(ctx context.Context, host string, blockID int, fileName string, data []byte) error {
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(data).
		SetHeader("Content-Type", "application/octet-stream").
		SetQueryParam("block_id", fmt.Sprintf("%d", blockID)).
		SetQueryParam("file_name", fileName).
		Post(host)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to send block, status code: %d", resp.StatusCode())
	}
	return nil
}

func (c *WorkerClient) GetObject(ctx context.Context, host, filename, blockNumber string) ([]byte, error) {
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParam("filename", filename).
		SetQueryParam("block_number", blockNumber).
		Get(host)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() < 200 || resp.StatusCode() > 299 {
		return nil, fmt.Errorf("failed to get object, status code: %d", resp.StatusCode())
	}
	downloadedBody := resp.Body()
	return downloadedBody, nil
}

func (c *WorkerClient) DeleteObject(ctx context.Context, host, filename string) error {
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParam("name", filename).
		Delete(host)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to delete object, status code: %d", resp.StatusCode())
	}
	return nil
}

func (c *WorkerClient) UpdateObject(ctx context.Context, host string, blockID int, fileName string, data []byte) error {
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(data).
		SetQueryParam("block_id", fmt.Sprintf("%d", blockID)).
		SetQueryParam("name", fileName).
		Patch(host)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to update block, status code: %d", resp.StatusCode())
	}
	return nil
}
