package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListChannels returns all channels for the current user.
func (c *Client) ListChannels(ctx context.Context) ([]gen.ChannelListItemResponse, error) {
	var result []gen.ChannelListItemResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/channels/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListAllChannels returns all channels.
func (c *Client) ListAllChannels(ctx context.Context) ([]gen.ChannelModel, error) {
	var result []gen.ChannelModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/channels/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetChannelsByUser returns channels for a specific user.
func (c *Client) GetChannelsByUser(ctx context.Context, userID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/users/{user_id}", map[string]string{"user_id": userID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateChannel creates a new channel.
func (c *Client) CreateChannel(ctx context.Context, form *gen.CreateChannelForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/channels/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetChannel returns a channel by ID.
func (c *Client) GetChannel(ctx context.Context, id string) (*gen.ChannelFullResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}", map[string]string{"id": id})
	var result gen.ChannelFullResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChannelMembers returns the members of a channel.
func (c *Client) GetChannelMembers(ctx context.Context, id string) (*gen.UserListResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}/members", map[string]string{"id": id})
	var result gen.UserListResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateChannelActiveMember updates the active status of a channel member.
func (c *Client) UpdateChannelActiveMember(ctx context.Context, id string, form *gen.UpdateActiveMemberForm) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/members/active", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return false, err
	}
	return result, nil
}

// AddChannelMembers adds members to a channel.
func (c *Client) AddChannelMembers(ctx context.Context, id string, form *gen.UpdateMembersForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/update/members/add", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RemoveChannelMembers removes members from a channel.
func (c *Client) RemoveChannelMembers(ctx context.Context, id string, form *gen.RemoveMembersForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/update/members/remove", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateChannel updates a channel by ID.
func (c *Client) UpdateChannel(ctx context.Context, id string, form *gen.ChannelForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteChannel deletes a channel by ID.
func (c *Client) DeleteChannel(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// ListChannelMessagesOptions holds optional query params for ListChannelMessages.
type ListChannelMessagesOptions struct {
	Skip  int
	Limit int
}

func (o ListChannelMessagesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Skip > 0 {
		q["skip"] = strconv.Itoa(o.Skip)
	}
	if o.Limit > 0 {
		q["limit"] = strconv.Itoa(o.Limit)
	}
	return q
}

// ListChannelMessages returns messages in a channel.
func (c *Client) ListChannelMessages(ctx context.Context, channelID string, opts ListChannelMessagesOptions) ([]gen.MessageUserResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages", map[string]string{"id": channelID})
	var result []gen.MessageUserResponse
	if err := c.doQuery(ctx, http.MethodGet, path, opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListPinnedMessages returns pinned messages in a channel.
func (c *Client) ListPinnedMessages(ctx context.Context, channelID string) ([]gen.MessageWithReactionsResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/pinned", map[string]string{"id": channelID})
	var result []gen.MessageWithReactionsResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SendChannelMessage sends a message to a channel.
func (c *Client) SendChannelMessage(ctx context.Context, channelID string, form *gen.OpenWebuiModelsMessagesMessageForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/post", map[string]string{"id": channelID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetChannelMessage returns a specific message in a channel.
func (c *Client) GetChannelMessage(ctx context.Context, channelID, messageID string) (*gen.MessageResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result gen.MessageResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChannelMessageData returns the data of a specific message.
func (c *Client) GetChannelMessageData(ctx context.Context, channelID, messageID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/data", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PinChannelMessage pins or unpins a message.
func (c *Client) PinChannelMessage(ctx context.Context, channelID, messageID string, form *gen.PinMessageForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/pin", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetMessageThread returns the thread replies for a message.
func (c *Client) GetMessageThread(ctx context.Context, channelID, messageID string) ([]gen.MessageUserResponse, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/thread", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result []gen.MessageUserResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateChannelMessage updates a specific message in a channel.
func (c *Client) UpdateChannelMessage(ctx context.Context, channelID, messageID string, form *gen.OpenWebuiModelsMessagesMessageForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/update", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddMessageReaction adds a reaction to a message.
func (c *Client) AddMessageReaction(ctx context.Context, channelID, messageID string, form *gen.ReactionForm) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/reactions/add", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result bool
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return false, err
	}
	return result, nil
}

// RemoveMessageReaction removes a reaction from a message.
func (c *Client) RemoveMessageReaction(ctx context.Context, channelID, messageID string, form *gen.ReactionForm) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/reactions/remove", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result bool
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return false, err
	}
	return result, nil
}

// DeleteChannelMessage deletes a message from a channel.
func (c *Client) DeleteChannelMessage(ctx context.Context, channelID, messageID string) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/messages/{message_id}/delete", map[string]string{
		"id":         channelID,
		"message_id": messageID,
	})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetChannelWebhookProfileImage returns the profile image for a channel webhook.
func (c *Client) GetChannelWebhookProfileImage(ctx context.Context, webhookID string) ([]byte, error) {
	path := c.buildURL("/api/v1/channels/webhooks/{webhook_id}/profile/image", map[string]string{"webhook_id": webhookID})
	resp, err := c.doRaw(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// ListChannelWebhooks returns all webhooks for a channel.
func (c *Client) ListChannelWebhooks(ctx context.Context, channelID string) ([]gen.ChannelWebhookModel, error) {
	path := c.buildURL("/api/v1/channels/{id}/webhooks", map[string]string{"id": channelID})
	var result []gen.ChannelWebhookModel
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateChannelWebhook creates a webhook for a channel.
func (c *Client) CreateChannelWebhook(ctx context.Context, channelID string, form *gen.ChannelWebhookForm) (*gen.ChannelWebhookModel, error) {
	path := c.buildURL("/api/v1/channels/{id}/webhooks/create", map[string]string{"id": channelID})
	var result gen.ChannelWebhookModel
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateChannelWebhook updates a webhook for a channel.
func (c *Client) UpdateChannelWebhook(ctx context.Context, channelID, webhookID string, form *gen.ChannelWebhookForm) (*gen.ChannelWebhookModel, error) {
	path := c.buildURL("/api/v1/channels/{id}/webhooks/{webhook_id}/update", map[string]string{
		"id":         channelID,
		"webhook_id": webhookID,
	})
	var result gen.ChannelWebhookModel
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteChannelWebhook deletes a webhook from a channel.
func (c *Client) DeleteChannelWebhook(ctx context.Context, channelID, webhookID string) (bool, error) {
	path := c.buildURL("/api/v1/channels/{id}/webhooks/{webhook_id}/delete", map[string]string{
		"id":         channelID,
		"webhook_id": webhookID,
	})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// SendWebhookMessage sends a message via a webhook (public endpoint).
func (c *Client) SendWebhookMessage(ctx context.Context, webhookID, token string, form *gen.WebhookMessageForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/channels/webhooks/{webhook_id}/{token}", map[string]string{
		"webhook_id": webhookID,
		"token":      token,
	})
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
