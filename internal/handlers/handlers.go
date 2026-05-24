package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"crawler-manager/internal/db"
	"crawler-manager/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	redBold  = "\033[1;31m"
	reset    = "\033[0m"
	yellow   = "\033[1;33m"
)

type HeartbeatRequest struct {
	NodeID     string  `json:"node_id" binding:"required"`
	Name       string  `json:"name"`
	IP         string  `json:"ip"`
	Region     string  `json:"region"`
	CPU        float64 `json:"cpu" binding:"gte=0,lte=100"`
	Memory     float64 `json:"memory" binding:"gte=0,lte=100"`
	CrawlSpeed float64 `json:"crawl_speed" binding:"gte=0"`
}

func logWarn(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(os.Stderr, "%s%s%s\n", yellow, msg, reset)
}

func logCrawlSpeedAlert(node models.Node, oldSpeed, newSpeed float64) {
	alert := fmt.Sprintf(
		"[ALERT] 节点 %s (%s) 爬速从 %.2f 骤降至 0！IP: %s, Region: %s",
		node.ID, node.Name, oldSpeed, node.IP, node.Region,
	)
	fmt.Fprintf(os.Stderr, "%s%s%s\n", redBold, alert, reset)
}

func HandleHeartbeat(c *gin.Context) {
	var req HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()

	var node models.Node
	err := db.DB.Where("id = ?", req.NodeID).First(&node).Error
	if err != nil {
		node = models.Node{
			ID:         req.NodeID,
			Name:       req.Name,
			IP:         req.IP,
			Region:     req.Region,
			Status:     "online",
			CPU:        req.CPU,
			Memory:     req.Memory,
			CrawlSpeed: req.CrawlSpeed,
			LastSeenAt: now,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		if err := db.DB.Create(&node).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create node"})
			return
		}
	} else {
		prevSpeed := node.CrawlSpeed
		prevName := node.Name

		updates := map[string]interface{}{
			"status":       "online",
			"cpu":          req.CPU,
			"memory":       req.Memory,
			"crawl_speed":  req.CrawlSpeed,
			"last_seen_at": now,
			"updated_at":   now,
		}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.IP != "" {
			updates["ip"] = req.IP
		}
		if req.Region != "" {
			updates["region"] = req.Region
		}
		if err := db.DB.Model(&node).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update node"})
			return
		}

		if prevSpeed > 0 && req.CrawlSpeed == 0 {
			detectName := req.Name
			if detectName == "" {
				detectName = prevName
			}
			logCrawlSpeedAlert(
				models.Node{ID: node.ID, Name: detectName, IP: node.IP, Region: node.Region},
				prevSpeed, req.CrawlSpeed,
			)

			anomaly := models.Anomaly{
				NodeID:    req.NodeID,
				NodeName:  detectName,
				Type:      models.AnomalyCrawlSpeedZero,
				Message:   fmt.Sprintf("爬速从 %.2f 骤降至 0", prevSpeed),
				Detail:    fmt.Sprintf("node_id=%s, name=%s, prev_speed=%.2f, current_speed=0, cpu=%.2f, memory=%.2f", req.NodeID, detectName, prevSpeed, req.CPU, req.Memory),
				Resolved:  false,
				CreatedAt: now,
			}
			if err := db.DB.Create(&anomaly).Error; err != nil {
				logWarn("failed to persist anomaly for node %s: %v", req.NodeID, err)
			}
		} else if prevSpeed == 0 && req.CrawlSpeed > 0 {
			var unresolved models.Anomaly
			result := db.DB.Where(
				"node_id = ? AND type = ? AND resolved = ?",
				req.NodeID, models.AnomalyCrawlSpeedZero, false,
			).Order("created_at DESC").First(&unresolved)
			if result.Error == nil {
				resolveTime := now
				db.DB.Model(&unresolved).Updates(map[string]interface{}{
					"resolved":    true,
					"resolved_at": &resolveTime,
				})
				logWarn("节点 %s 爬速恢复至 %.2f，异常已自动标记为已解决", req.NodeID, req.CrawlSpeed)
			}
		}
	}

	heartbeat := models.Heartbeat{
		NodeID:     req.NodeID,
		CPU:        req.CPU,
		Memory:     req.Memory,
		CrawlSpeed: req.CrawlSpeed,
		ReportedAt: now,
	}
	if err := db.DB.Create(&heartbeat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save heartbeat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "node_id": req.NodeID})
}

type LostNodeSummary struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	IP         string    `json:"ip"`
	Region     string    `json:"region"`
	LastSeenAt time.Time `json:"last_seen_at"`
	OfflineFor string    `json:"offline_for"`
}

func HandleLostNodes(c *gin.Context) {
	threshold := 3 * time.Minute
	cutoff := time.Now().Add(-threshold)

	var nodes []models.Node
	if err := db.DB.Where("last_seen_at < ?", cutoff).Find(&nodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}

	now := time.Now()
	summary := make([]LostNodeSummary, 0, len(nodes))
	for _, n := range nodes {
		offlineDuration := now.Sub(n.LastSeenAt)
		summary = append(summary, LostNodeSummary{
			ID:         n.ID,
			Name:       n.Name,
			IP:         n.IP,
			Region:     n.Region,
			LastSeenAt: n.LastSeenAt,
			OfflineFor: offlineDuration.Round(time.Second).String(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"threshold_minutes": 3,
		"lost_count":        len(summary),
		"nodes":             summary,
	})
}

func HandleNodeList(c *gin.Context) {
	var nodes []models.Node
	if err := db.DB.Order("last_seen_at DESC").Find(&nodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(nodes), "nodes": nodes})
}

func HandleNodeDetail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "node id is required"})
		return
	}

	var node models.Node
	if err := db.DB.Where("id = ?", id).First(&node).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "node not found"})
		return
	}

	var heartbeats []models.Heartbeat
	db.DB.Where("node_id = ?", id).Order("reported_at DESC").Limit(50).Find(&heartbeats)

	var anomalies []models.Anomaly
	db.DB.Where("node_id = ?", id).Order("created_at DESC").Limit(20).Find(&anomalies)

	c.JSON(http.StatusOK, gin.H{
		"node":       node,
		"heartbeats": heartbeats,
		"anomalies":  anomalies,
	})
}

func HandleAnomalyList(c *gin.Context) {
	resolved := c.Query("resolved")
	query := db.DB.Model(&models.Anomaly{})

	if resolved != "" {
		query = query.Where("resolved = ?", resolved == "true")
	}

	var anomalies []models.Anomaly
	if err := query.Order("created_at DESC").Limit(200).Find(&anomalies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(anomalies), "anomalies": anomalies})
}

func HandleAnomalyResolve(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "anomaly id is required"})
		return
	}

	var anomaly models.Anomaly
	if err := db.DB.Where("id = ?", id).First(&anomaly).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "anomaly not found"})
		return
	}

	if anomaly.Resolved {
		c.JSON(http.StatusOK, gin.H{"status": "already resolved", "anomaly": anomaly})
		return
	}

	now := time.Now()
	if err := db.DB.Model(&anomaly).Updates(map[string]interface{}{
		"resolved":    true,
		"resolved_at": &now,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "resolved", "anomaly": anomaly})
}

func GenerateNodeID() string {
	return uuid.New().String()
}
