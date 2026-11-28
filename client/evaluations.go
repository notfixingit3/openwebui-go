package client

import (
	"context"
	"net/http"
)

// GetLeaderboard returns the evaluation leaderboard.
func (c *Client) GetLeaderboard(ctx context.Context) (*LeaderboardResponse, error) {
	var result LeaderboardResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/leaderboard", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelHistory returns the leaderboard history for a specific model.
func (c *Client) GetModelHistory(ctx context.Context, modelID string) (*ModelHistoryResponse, error) {
	var result ModelHistoryResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/evaluations/leaderboard/{model_id}/history", map[string]string{"model_id": modelID}, nil, &result); err != nil {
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
func (c *Client) UpdateEvaluationConfig(ctx context.Context, form *UpdateConfigForm) (map[string]any, error) {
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
func (c *Client) GetAllFeedbacks(ctx context.Context) ([]FeedbackResponse, error) {
	var result []FeedbackResponse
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
func (c *Client) GetAllFeedbackIDs(ctx context.Context) ([]FeedbackIdResponse, error) {
	var result []FeedbackIdResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/all/ids", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportAllFeedbacks exports all feedbacks.
func (c *Client) ExportAllFeedbacks(ctx context.Context) ([]FeedbackModel, error) {
	var result []FeedbackModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/all/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserFeedbacks returns all feedbacks by the current user.
func (c *Client) GetUserFeedbacks(ctx context.Context) ([]FeedbackUserResponse, error) {
	var result []FeedbackUserResponse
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
func (c *Client) ListFeedbacks(ctx context.Context) (*FeedbackListResponse, error) {
	var result FeedbackListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/evaluations/feedbacks/list", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateFeedback creates a new feedback entry.
func (c *Client) CreateFeedback(ctx context.Context, form *FeedbackForm) (*FeedbackModel, error) {
	var result FeedbackModel
	if err := c.do(ctx, http.MethodPost, "/api/v1/evaluations/feedback", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFeedback returns a feedback by ID.
func (c *Client) GetFeedback(ctx context.Context, id string) (*FeedbackModel, error) {
	var result FeedbackModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/evaluations/feedback/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateFeedback updates a feedback by ID.
func (c *Client) UpdateFeedback(ctx context.Context, id string, form *FeedbackForm) (*FeedbackModel, error) {
	var result FeedbackModel
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/evaluations/feedback/{id}", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFeedback deletes a feedback by ID.
func (c *Client) DeleteFeedback(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/evaluations/feedback/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
