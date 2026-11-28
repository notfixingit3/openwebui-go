package client

import (
	"context"
	"net/http"
	"strconv"
)

// ListSessionChatsOptions holds optional parameters for ListSessionChats and ListChats.
type ListSessionChatsOptions struct {
	Page           int
	IncludePinned  *bool
	IncludeFolders *bool
}

func (o ListSessionChatsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	if o.IncludePinned != nil {
		q["include_pinned"] = strconv.FormatBool(*o.IncludePinned)
	}
	if o.IncludeFolders != nil {
		q["include_folders"] = strconv.FormatBool(*o.IncludeFolders)
	}
	return q
}

// ListChatsFilterOptions holds optional filter/pagination params for
// archived, shared, and user-specific chat listing endpoints.
type ListChatsFilterOptions struct {
	Page      int
	Query     string
	OrderBy   string
	Direction string
}

func (o ListChatsFilterOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.OrderBy != "" {
		q["order_by"] = o.OrderBy
	}
	if o.Direction != "" {
		q["direction"] = o.Direction
	}
	return q
}

// SearchChatsOptions holds optional parameters for SearchChats.
type SearchChatsOptions struct {
	Page int
}

func (o SearchChatsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// ExportChatStatsOptions holds optional parameters for ExportChatStats.
type ExportChatStatsOptions struct {
	Page      int
	UpdatedAt string
	Stream    *bool
}

func (o ExportChatStatsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	if o.UpdatedAt != "" {
		q["updated_at"] = o.UpdatedAt
	}
	if o.Stream != nil {
		q["stream"] = strconv.FormatBool(*o.Stream)
	}
	return q
}

// UsageStatsOptions holds optional parameters for GetChatUsageStats.
type UsageStatsOptions struct {
	Page         int
	ItemsPerPage int
}

func (o UsageStatsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	if o.ItemsPerPage > 0 {
		q["items_per_page"] = strconv.Itoa(o.ItemsPerPage)
	}
	return q
}

// ListSessionChats returns the current user's chat list (title+id only) via GET /api/v1/chats/.
func (c *Client) ListSessionChats(ctx context.Context, opts ListSessionChatsOptions) ([]ChatTitleIdResponse, error) {
	var result []ChatTitleIdResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListChats returns the current user's chat list (title+id only) via GET /api/v1/chats/list.
func (c *Client) ListChats(ctx context.Context, opts ListSessionChatsOptions) ([]ChatTitleIdResponse, error) {
	var result []ChatTitleIdResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/list", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserChats returns all chats for the current user.
func (c *Client) GetUserChats(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/chats/all", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserArchivedChats returns all archived chats for the current user.
func (c *Client) GetUserArchivedChats(ctx context.Context) ([]ChatResponse, error) {
	var result []ChatResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/chats/all/archived", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllUserChatsInDB returns all chat records from the database for the current user.
func (c *Client) GetAllUserChatsInDB(ctx context.Context) ([]ChatResponse, error) {
	var result []ChatResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/chats/all/db", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllUserTags returns all unique tags used by the current user.
func (c *Client) GetAllUserTags(ctx context.Context) ([]TagModel, error) {
	var result []TagModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/chats/all/tags", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetArchivedSessionUserChatList returns the current user's archived chat list (title+id only).
func (c *Client) GetArchivedSessionUserChatList(ctx context.Context, opts ListChatsFilterOptions) ([]ChatTitleIdResponse, error) {
	var result []ChatTitleIdResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/archived", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPinnedChats returns the current user's pinned chats.
func (c *Client) GetPinnedChats(ctx context.Context) ([]ChatTitleIdResponse, error) {
	var result []ChatTitleIdResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/chats/pinned", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchChats searches the current user's chats by text.
func (c *Client) SearchChats(ctx context.Context, text string, opts SearchChatsOptions) ([]ChatTitleIdResponse, error) {
	q := opts.query()
	q["text"] = text
	var result []ChatTitleIdResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/search", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetChatsByTag returns chats matching a tag name filter.
func (c *Client) GetChatsByTag(ctx context.Context, form TagFilterForm) ([]ChatTitleIdResponse, error) {
	var result []ChatTitleIdResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/chats/tags", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserChatListByUserID returns a user's chat list by user ID.
func (c *Client) GetUserChatListByUserID(ctx context.Context, userID string, opts ListChatsFilterOptions) ([]ChatTitleIdResponse, error) {
	q := opts.query()
	q["user_id"] = userID
	var result []ChatTitleIdResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/list/user/{user_id}", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateChat creates a new chat from the provided form.
func (c *Client) CreateChat(ctx context.Context, form ChatForm) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/chats/new", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChat returns a single chat by its ID.
func (c *Client) GetChat(ctx context.Context, id string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateChat updates a chat by its ID.
func (c *Client) UpdateChat(ctx context.Context, id string, form ChatForm) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteChat deletes a single chat by its ID.
func (c *Client) DeleteChat(ctx context.Context, id string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/chats/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// DeleteAllUserChats deletes all chats for the current user.
func (c *Client) DeleteAllUserChats(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodDelete, "/api/v1/chats/", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// ArchiveChat archives a chat by its ID.
func (c *Client) ArchiveChat(ctx context.Context, id string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/archive", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ArchiveAllChats archives all chats for the current user.
func (c *Client) ArchiveAllChats(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/chats/archive/all", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// UnarchiveAllChats unarchives all chats for the current user.
func (c *Client) UnarchiveAllChats(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/chats/unarchive/all", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetSharedChatByID returns a shared chat by its share ID.
func (c *Client) GetSharedChatByID(ctx context.Context, shareID string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/share/{share_id}", map[string]string{"share_id": shareID}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSharedChatList returns the current user's shared chat list.
func (c *Client) GetSharedChatList(ctx context.Context, opts ListChatsFilterOptions) ([]SharedChatResponse, error) {
	var result []SharedChatResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/shared", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetSharedChatAccess returns the access grants for a shared chat.
func (c *Client) GetSharedChatAccess(ctx context.Context, id string) ([]any, error) {
	var result []any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/shared/{id}/access", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateSharedChatAccess updates access grants for a shared chat.
func (c *Client) UpdateSharedChatAccess(ctx context.Context, id string, form ChatAccessGrantsForm) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/shared/{id}/access/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ShareChat shares a chat by its ID.
func (c *Client) ShareChat(ctx context.Context, id string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/share", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteSharedChat removes the share on a chat by its ID.
func (c *Client) DeleteSharedChat(ctx context.Context, id string) (*bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/chats/{id}/share", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CloneSharedChat clones a shared chat by the original chat ID.
func (c *Client) CloneSharedChat(ctx context.Context, id string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/clone/shared", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CloneChat clones a chat by its ID with an optional new title.
func (c *Client) CloneChat(ctx context.Context, id string, title *string) (*ChatResponse, error) {
	var req *CloneForm
	if title != nil {
		req = &CloneForm{Title: title}
	}
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/clone", map[string]string{"id": id}, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// PinChat pins or unpins a chat by its ID.
func (c *Client) PinChat(ctx context.Context, id string) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/pin", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPinnedStatus returns the pinned status of a chat.
func (c *Client) GetPinnedStatus(ctx context.Context, id string) (*bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/{id}/pinned", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChatsByFolder returns all chats in a given folder.
func (c *Client) GetChatsByFolder(ctx context.Context, folderID string) ([]ChatResponse, error) {
	var result []ChatResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/folder/{folder_id}", map[string]string{"folder_id": folderID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetChatListByFolder returns a chat list (title+id) for a given folder.
func (c *Client) GetChatListByFolder(ctx context.Context, folderID string, page int) (map[string]any, error) {
	q := map[string]string{"folder_id": folderID}
	if page > 0 {
		q["page"] = strconv.Itoa(page)
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/folder/{folder_id}/list", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateChatFolder sets the folder for a chat.
func (c *Client) UpdateChatFolder(ctx context.Context, id string, form ChatFolderIdForm) (*ChatResponse, error) {
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/folder", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChatTags returns tags for a chat.
func (c *Client) GetChatTags(ctx context.Context, id string) ([]TagModel, error) {
	var result []TagModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/{id}/tags", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddChatTag adds a tag to a chat.
func (c *Client) AddChatTag(ctx context.Context, id string, form TagForm) ([]TagModel, error) {
	var result []TagModel
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/tags", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteChatTag deletes a tag from a chat.
func (c *Client) DeleteChatTag(ctx context.Context, id string, form TagForm) ([]TagModel, error) {
	var result []TagModel
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/chats/{id}/tags", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAllChatTags removes all tags from a chat.
func (c *Client) DeleteAllChatTags(ctx context.Context, id string) (*bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/chats/{id}/tags/all", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateChatMessage updates a specific message in a chat.
func (c *Client) UpdateChatMessage(ctx context.Context, id, messageID, content string) (*ChatResponse, error) {
	body := OpenWebuiRoutersChatsMessageForm{Content: content}
	var result ChatResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/messages/{message_id}", map[string]string{
		"id":         id,
		"message_id": messageID,
	}, body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendChatMessageEvent sends an event for a specific message in a chat.
func (c *Client) SendChatMessageEvent(ctx context.Context, id, messageID string, form EventForm) (*bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/chats/{id}/messages/{message_id}/event", map[string]string{
		"id":         id,
		"message_id": messageID,
	}, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ImportChats imports chats from the provided form.
func (c *Client) ImportChats(ctx context.Context, form ChatsImportForm) ([]ChatResponse, error) {
	var result []ChatResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/chats/import", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportChatStats exports chat statistics.
func (c *Client) ExportChatStats(ctx context.Context, opts ExportChatStatsOptions) (*ChatStatsExportList, error) {
	var result ChatStatsExportList
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/stats/export", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportSingleChatStats exports statistics for a single chat.
func (c *Client) ExportSingleChatStats(ctx context.Context, chatID string) (*ChatStatsExport, error) {
	var result ChatStatsExport
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/stats/export/{chat_id}", map[string]string{"chat_id": chatID}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChatUsageStats returns usage statistics for the current user's chats.
func (c *Client) GetChatUsageStats(ctx context.Context, opts UsageStatsOptions) (*ChatUsageStatsListResponse, error) {
	var result ChatUsageStatsListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/chats/stats/usage", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
