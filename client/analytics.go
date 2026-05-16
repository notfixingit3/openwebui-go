package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// AnalyticsOptions holds optional query params for analytics endpoints.
type AnalyticsOptions struct {
	StartDate   string
	EndDate     string
	GroupID     string
	Granularity string
	UserID      string
	ChatID      string
	ModelID     string
	Skip        int
	Limit       int
	Days        int
}

func (o AnalyticsOptions) query() map[string]string {
	q := map[string]string{}
	if o.StartDate != "" {
		q["start_date"] = o.StartDate
	}
	if o.EndDate != "" {
		q["end_date"] = o.EndDate
	}
	if o.GroupID != "" {
		q["group_id"] = o.GroupID
	}
	if o.Granularity != "" {
		q["granularity"] = o.Granularity
	}
	if o.UserID != "" {
		q["user_id"] = o.UserID
	}
	if o.ChatID != "" {
		q["chat_id"] = o.ChatID
	}
	if o.ModelID != "" {
		q["model_id"] = o.ModelID
	}
	if o.Skip > 0 {
		q["skip"] = strconv.Itoa(o.Skip)
	}
	if o.Limit > 0 {
		q["limit"] = strconv.Itoa(o.Limit)
	}
	if o.Days > 0 {
		q["days"] = strconv.Itoa(o.Days)
	}
	return q
}

// GetAnalyticsModels returns model analytics.
func (c *Client) GetAnalyticsModels(ctx context.Context, opts AnalyticsOptions) (*gen.ModelAnalyticsResponse, error) {
	var result gen.ModelAnalyticsResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/models", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAnalyticsUsers returns user analytics.
func (c *Client) GetAnalyticsUsers(ctx context.Context, opts AnalyticsOptions) (*gen.UserAnalyticsResponse, error) {
	var result gen.UserAnalyticsResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/users", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAnalyticsMessages returns message analytics.
func (c *Client) GetAnalyticsMessages(ctx context.Context, opts AnalyticsOptions) ([]gen.ChatMessageModel, error) {
	var result []gen.ChatMessageModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/messages", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAnalyticsSummary returns the analytics summary.
func (c *Client) GetAnalyticsSummary(ctx context.Context, opts AnalyticsOptions) (*gen.SummaryResponse, error) {
	var result gen.SummaryResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/summary", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAnalyticsDaily returns daily analytics.
func (c *Client) GetAnalyticsDaily(ctx context.Context, opts AnalyticsOptions) (*gen.DailyStatsResponse, error) {
	var result gen.DailyStatsResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/daily", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAnalyticsTokens returns token usage analytics.
func (c *Client) GetAnalyticsTokens(ctx context.Context, opts AnalyticsOptions) (*gen.TokenUsageResponse, error) {
	var result gen.TokenUsageResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/analytics/tokens", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelChats returns chats for a specific model.
func (c *Client) GetModelChats(ctx context.Context, modelID string, opts AnalyticsOptions) (*gen.ModelChatsResponse, error) {
	q := opts.query()
	q["model_id"] = modelID
	path := c.buildURL("/api/v1/analytics/models/{model_id}/chats", q)
	var result gen.ModelChatsResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelOverview returns the overview for a specific model.
func (c *Client) GetModelOverview(ctx context.Context, modelID string, opts AnalyticsOptions) (*gen.ModelOverviewResponse, error) {
	q := opts.query()
	q["model_id"] = modelID
	path := c.buildURL("/api/v1/analytics/models/{model_id}/overview", q)
	var result gen.ModelOverviewResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
