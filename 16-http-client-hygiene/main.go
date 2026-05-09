package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

type APIClient struct {
	client     *http.Client
	bufferPool sync.Pool
}

// NewAPIClient initializes a client with high-performance defaults.
func NewAPIClient() *APIClient {
	// 1. TODO: Configure a custom http.Transport.
	// Focus on MaxIdleConnsPerHost and timeouts for Dial/TLS handshake.
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConnsPerHost: 4,
		ForceAttemptHTTP2:   true,
	}

	return &APIClient{
		client: &http.Client{
			Transport: transport,
			Timeout:   15 * time.Second,
		},
		bufferPool: sync.Pool{
			New: func() any {
				return new(bytes.Buffer)
			},
		},
	}
}

func (c *APIClient) GetJSON(ctx context.Context, url string, out any) (err error) {
	// 3. TODO: Use the 'before and defer' pattern with an anonymous func

	startTime := time.Now()
	status := 0
	defer func() {
		slog.Info("api call",
			"url", url,
			"status", status,
			"latency", time.Since(startTime),
			"error", err,
		)
	}()

	// 4. TODO: Create the request using the passed-in context.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}

	// 5. TODO: Where does the defer resp.Body.Close() go?

	pool := c.bufferPool.Get().(*bytes.Buffer)
	pool.Reset()
	defer func() {

		if int64(pool.Cap()) <= 4*1024 {
			pool.Reset()
			c.bufferPool.Put(pool)
		}
	}()
	defer resp.Body.Close()
	status = resp.StatusCode

	if resp.StatusCode != http.StatusOK {
		// 6. TODO: Implement "Safe Draining".
		limited := io.LimitReader(resp.Body, 4*1024)
		tee := io.TeeReader(limited, pool)
		if _, err := io.Copy(io.Discard, tee); err != nil {
			slog.Error("api error", "status", resp.StatusCode, "error", err)
			slog.Warn("draining body failed", "error", err)
			return fmt.Errorf("api error: %d", resp.StatusCode)
		}
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			slog.Warn("draining body failed", "error", err)
			return fmt.Errorf("api error: %d", resp.StatusCode)
		}
		// safe draining meaning i have to call the draining on a limiter
		// Use io.LimitReader to read the first 4KB of an error for logging,
		// then io.Copy(io.Discard, ...) the rest to allow connection reuse.
		return fmt.Errorf("api error: %d", resp.StatusCode)
	}
	// we are good to go here

	// 7. TODO: Decode the JSON.
	// Bonus: Should you drain the body after decoding to be 100% sure?
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		slog.Warn("draining body failed", "error", err)
	}
	return nil
}
func main() {

	// 1. TODO: Initialize structured logger (optional but useful for API debugging)
	slog.SetDefault(slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	))

	// 2. TODO: Create API client instance
	client := NewAPIClient()

	// 3. TODO: Define response model (matches JSON placeholder API)
	type Todo struct {
		UserID    int    `json:"userId"`
		ID        int    `json:"id"`
		Title     string `json:"title"`
		Completed bool   `json:"completed"`
	}

	var result Todo

	// 4. TODO: Create context with timeout to avoid hanging requests
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 5. TODO: Call API and decode JSON response
	err := client.GetJSON(
		ctx,
		"https://jsonplaceholder.typicode.com/todos/1",
		&result,
	)

	// 6. TODO: Handle error from API call
	if err != nil {
		slog.Error("failed api request", "error", err)
		return
	}

	// 7. TODO: Print result to verify decoding works
	fmt.Println("---- API RESULT ----")
	fmt.Printf("UserID   : %d\n", result.UserID)
	fmt.Printf("ID       : %d\n", result.ID)
	fmt.Printf("Title    : %s\n", result.Title)
	fmt.Printf("Completed: %v\n", result.Completed)

	// 8. TODO: Optional - show success log
	slog.Info("request completed successfully")
}
