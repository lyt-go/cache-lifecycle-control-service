package model

import (
	"strings"
	"time"
)

const (
	ClientStatusActive   = "active"
	ClientStatusDisabled = "disabled"
)

// Client 表示访问缓存服务的客户端/租户，凭 api_key 识别。
type Client struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Client) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.APIKey = strings.TrimSpace(c.APIKey)
	if c.Name == "" {
		return NewValidationError("name", "客户端名称不能为空")
	}
	if c.APIKey == "" {
		return NewValidationError("api_key", "API Key 不能为空")
	}
	if c.Status == "" {
		c.Status = ClientStatusActive
	}
	if c.Status != ClientStatusActive && c.Status != ClientStatusDisabled {
		return NewValidationError("status", "客户端状态不合法")
	}
	return nil
}

// ClientFilter 客户端筛选条件。
type ClientFilter struct {
	Status  string
	Keyword string
}

func (f ClientFilter) Match(c *Client) bool {
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) {
			return false
		}
	}
	return true
}
