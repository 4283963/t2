package models

import (
	"time"
)

type Node struct {
	ID          string    `gorm:"column:id;primaryKey" json:"id"`
	Name        string    `gorm:"column:name;size:128" json:"name"`
	IP          string    `gorm:"column:ip;size:64" json:"ip"`
	Region      string    `gorm:"column:region;size:64" json:"region"`
	Status      string    `gorm:"column:status;size:32;index" json:"status"`
	CPU         float64   `gorm:"column:cpu" json:"cpu"`
	Memory      float64   `gorm:"column:memory" json:"memory"`
	CrawlSpeed  float64   `gorm:"column:crawl_speed" json:"crawl_speed"`
	LastSeenAt  time.Time `gorm:"column:last_seen_at;index" json:"last_seen_at"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Node) TableName() string {
	return "nodes"
}

type Heartbeat struct {
	ID         uint      `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	NodeID     string    `gorm:"column:node_id;index;size:64" json:"node_id"`
	CPU        float64   `gorm:"column:cpu" json:"cpu"`
	Memory     float64   `gorm:"column:memory" json:"memory"`
	CrawlSpeed float64   `gorm:"column:crawl_speed" json:"crawl_speed"`
	ReportedAt time.Time `gorm:"column:reported_at;index" json:"reported_at"`
}

func (Heartbeat) TableName() string {
	return "heartbeats"
}

type AnomalyType string

const (
	AnomalyCrawlSpeedZero AnomalyType = "crawl_speed_zero"
)

type Anomaly struct {
	ID         uint       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	NodeID     string     `gorm:"column:node_id;index;size:64" json:"node_id"`
	NodeName   string     `gorm:"column:node_name;size:128" json:"node_name"`
	Type       AnomalyType `gorm:"column:type;size:64;index" json:"type"`
	Message    string     `gorm:"column:message;size:1024" json:"message"`
	Detail     string     `gorm:"column:detail;size:2048" json:"detail"`
	Resolved   bool       `gorm:"column:resolved;default:false;index" json:"resolved"`
	CreatedAt  time.Time  `gorm:"column:created_at;index" json:"created_at"`
	ResolvedAt *time.Time `gorm:"column:resolved_at" json:"resolved_at"`
}

func (Anomaly) TableName() string {
	return "anomalies"
}
