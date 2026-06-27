package db

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/hanwei/weagent/internal/types"
)

func SaveSession(sessionID string, messages []types.Message) error {
	data, err := json.Marshal(messages)
	if err != nil {
		return err
	}

	var existing SessionStore
	result := DB.Where("session_id = ?", sessionID).First(&existing)
	if result.Error == nil {
		return DB.Model(&existing).Updates(map[string]interface{}{
			"messages":   string(data),
			"updated_at": time.Now(),
		}).Error
	}

	return DB.Create(&SessionStore{
		SessionID: sessionID,
		Messages:  string(data),
	}).Error
}

func LoadSession(sessionID string) ([]types.Message, error) {
	var record SessionStore
	if err := DB.Where("session_id = ?", sessionID).First(&record).Error; err != nil {
		return nil, err
	}

	var messages []types.Message
	if err := json.Unmarshal([]byte(record.Messages), &messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func DeleteSession(sessionID string) error {
	return DB.Where("session_id = ?", sessionID).Delete(&SessionStore{}).Error
}

func ListSessions() ([]string, error) {
	var records []SessionStore
	if err := DB.Order("updated_at desc").Find(&records).Error; err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.SessionID)
	}
	return ids, nil
}

func ClearAllSessions() error {
	slog.Info("clearing all sessions from database")
	return DB.Where("1 = 1").Delete(&SessionStore{}).Error
}
