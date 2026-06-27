package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/hanwei/weagent/internal/db"
)

type PrometheusService struct {
	http *http.Client
}

func NewPrometheusService() *PrometheusService {
	return &PrometheusService{
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type QueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  []interface{}     `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func (s *PrometheusService) GetSources() ([]db.PrometheusSource, error) {
	var sources []db.PrometheusSource
	if err := db.DB.Find(&sources).Error; err != nil {
		return nil, err
	}
	return sources, nil
}

func (s *PrometheusService) CreateSource(name, urlStr, username, password string) (*db.PrometheusSource, error) {
	source := &db.PrometheusSource{
		Name:     name,
		URL:      urlStr,
		Username: username,
		Password: password,
	}
	if err := db.DB.Create(source).Error; err != nil {
		return nil, fmt.Errorf("create source: %w", err)
	}
	return source, nil
}

func (s *PrometheusService) DeleteSource(id uint) error {
	return db.DB.Delete(&db.PrometheusSource{}, id).Error
}

func (s *PrometheusService) Query(ctx context.Context, sourceID uint, query string) (*QueryResult, error) {
	var source db.PrometheusSource
	if err := db.DB.First(&source, sourceID).Error; err != nil {
		return nil, fmt.Errorf("source not found: %w", err)
	}

	apiURL := fmt.Sprintf("%s/api/v1/query?query=%s", source.URL, url.QueryEscape(query))
	slog.Debug("prometheus query", "url", apiURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if source.Username != "" {
		req.SetBasicAuth(source.Username, source.Password)
	}

	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prometheus error (status %d): %s", resp.StatusCode, string(body))
	}

	var result QueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &result, nil
}

func (s *PrometheusService) QueryRange(ctx context.Context, sourceID uint, query, start, end, step string) (*QueryResult, error) {
	var source db.PrometheusSource
	if err := db.DB.First(&source, sourceID).Error; err != nil {
		return nil, fmt.Errorf("source not found: %w", err)
	}

	u := fmt.Sprintf("%s/api/v1/query_range?query=%s&start=%s&end=%s&step=%s",
		source.URL, url.QueryEscape(query), start, end, step)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if source.Username != "" {
		req.SetBasicAuth(source.Username, source.Password)
	}

	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var result QueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &result, nil
}

func (s *PrometheusService) TestConnection(ctx context.Context, sourceID uint) error {
	result, err := s.Query(ctx, sourceID, "up")
	if err != nil {
		return err
	}
	if result.Status != "success" {
		return fmt.Errorf("prometheus returned status: %s", result.Status)
	}
	return nil
}
