package db

import (
	"time"
)

type SystemConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"uniqueIndex;size:255" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	Category  string    `gorm:"size:100;default:general" json:"category"`
	Label     string    `gorm:"size:255" json:"label"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Issue struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:500" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Reporter    string    `gorm:"size:255" json:"reporter"`
	Assignee    string    `gorm:"size:255" json:"assignee"`
	Status      string    `gorm:"size:50;default:open" json:"status"`
	Priority    string    `gorm:"size:50;default:medium" json:"priority"`
	GroupID     string    `gorm:"size:255" json:"group_id"`
	MsgID       string    `gorm:"size:255" json:"msg_id"`
	Notified    bool      `gorm:"default:false" json:"notified"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PrometheusSource struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255" json:"name"`
	URL       string    `gorm:"size:500" json:"url"`
	Username  string    `gorm:"size:255" json:"username"`
	Password  string    `gorm:"size:500" json:"password"`
	IsDefault bool      `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SessionStore struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SessionID string    `gorm:"uniqueIndex;size:255" json:"session_id"`
	Messages  string    `gorm:"type:text" json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type K8sCluster struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:255" json:"name"`
	APIEndpoint string    `gorm:"size:500" json:"api_endpoint"`
	KubeConfig  string    `gorm:"type:text" json:"kube_config"`
	AuthType    string    `gorm:"size:50" json:"auth_type"`
	Token       string    `gorm:"size:1000" json:"token"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	Status      string    `gorm:"size:50;default:unknown" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
