package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListSkills returns all skills for the current user.
func (c *Client) ListSkills(ctx context.Context) ([]gen.SkillUserResponse, error) {
	var result []gen.SkillUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/skills/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListSkillDetails returns all skills with access details.
func (c *Client) ListSkillDetails(ctx context.Context) (*gen.SkillAccessListResponse, error) {
	var result gen.SkillAccessListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/skills/list", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportSkills exports all skills.
func (c *Client) ExportSkills(ctx context.Context) ([]gen.SkillModel, error) {
	var result []gen.SkillModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/skills/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateSkill creates a new skill.
func (c *Client) CreateSkill(ctx context.Context, form *gen.SkillForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/skills/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetSkill returns a skill by ID.
func (c *Client) GetSkill(ctx context.Context, id string) (*gen.SkillAccessResponse, error) {
	path := c.buildURL("/api/v1/skills/id/{id}", map[string]string{"id": id})
	var result gen.SkillAccessResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateSkill updates a skill by ID.
func (c *Client) UpdateSkill(ctx context.Context, id string, form *gen.SkillForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/skills/id/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateSkillAccess updates the access grants for a skill.
func (c *Client) UpdateSkillAccess(ctx context.Context, id string, form *gen.SkillAccessGrantsForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/skills/id/{id}/access/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ToggleSkill toggles a skill's active state.
func (c *Client) ToggleSkill(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/skills/id/{id}/toggle", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteSkill deletes a skill by ID.
func (c *Client) DeleteSkill(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/skills/id/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
