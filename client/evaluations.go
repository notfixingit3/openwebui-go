package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetLeaderboard returns the evaluation leaderboard.
func (c *Client) GetLeaderboard(ctx context.Context) (*gen.LeaderboardResponse, error) {
	var result gen.LeaderboardResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/leaderboard", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelHistory returns the leaderboard history for a specific model.
func (c *Client) GetModelHistory(ctx context.Context, modelID string) (*gen.ModelHistoryResponse, error) {
	path := c.buildURL("/api/v1/evaluations/leaderboard/{model_id}/history", map[string]string{"model_id": modelID})
	var result gen.ModelHistoryResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetEvaluationConfig returns the evaluation configuration.
func (c *Client) GetEvaluationConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEvaluationConfig updates the evaluation configuration.
func (c *Client) UpdateEvaluationConfig(ctx context.Context, form *gen.UpdateConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/evaluations/config", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListEvaluationModels returns the list of evaluation model IDs.
func (c *Client) ListEvaluationModels(ctx context.Context) ([]string, error) {
	var result []string
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/models", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllFeedbacks returns all feedbacks.
func (c *Client) GetAllFeedbacks(ctx context.Context) ([]gen.FeedbackResponse, error) {
	var result []gen.FeedbackResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/all", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAllFeedbacks deletes all feedbacks.
func (c *Client) DeleteAllFeedbacks(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/api/v1/evaluations/feedbacks/all", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllFeedbackIDs returns all feedback IDs.
func (c *Client) GetAllFeedbackIDs(ctx context.Context) ([]gen.FeedbackIdResponse, error) {
	var result []gen.FeedbackIdResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/all/ids", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportAllFeedbacks exports all feedbacks.
func (c *Client) ExportAllFeedbacks(ctx context.Context) ([]gen.FeedbackModel, error) {
	var result []gen.FeedbackModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/all/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserFeedbacks returns all feedbacks by the current user.
func (c *Client) GetUserFeedbacks(ctx context.Context) ([]gen.FeedbackUserResponse, error) {
	var result []gen.FeedbackUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/user", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteFeedbacks deletes feedbacks (bulk).
func (c *Client) DeleteFeedbacks(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodDelete, "/api/v1/evaluations/feedbacks", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// ListFeedbacks returns a paginated list of feedbacks.
func (c *Client) ListFeedbacks(ctx context.Context) (*gen.FeedbackListResponse, error) {
	var result gen.FeedbackListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/list", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateFeedback creates a new feedback entry.
func (c *Client) CreateFeedback(ctx context.Context, form *gen.FeedbackForm) (*gen.FeedbackModel, error) {
	var result gen.FeedbackModel
	if err := c.do(ctx, http.MethodPost, "/api/v1/evaluations/feedback", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFeedback returns a feedback by ID.
func (c *Client) GetFeedback(ctx context.Context, id string) (*gen.FeedbackModel, error) {
	path := c.buildURL("/api/v1/evaluations/feedback/{id}", map[string]string{"id": id})
	var result gen.FeedbackModel
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateFeedback updates a feedback by ID.
func (c *Client) UpdateFeedback(ctx context.Context, id string, form *gen.FeedbackForm) (*gen.FeedbackModel, error) {
	path := c.buildURL("/api/v1/evaluations/feedback/{id}", map[string]string{"id": id})
	var result gen.FeedbackModel
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFeedback deletes a feedback by ID.
func (c *Client) DeleteFeedback(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/evaluations/feedback/{id}", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
