package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/hanwei/weagent/internal/db"
)

type IssueService struct {
	wework Notifier
}

type Notifier interface {
	SendText(ctx context.Context, toUser, content string) error
	SendMarkdown(ctx context.Context, toUser, content string) error
}

func NewIssueService(notifier Notifier) *IssueService {
	return &IssueService{wework: notifier}
}

func (s *IssueService) Create(title, description, reporter, groupID, msgID, priority string) (*db.Issue, error) {
	if priority == "" {
		priority = "medium"
	}
	issue := &db.Issue{
		Title:       title,
		Description: description,
		Reporter:    reporter,
		Status:      "open",
		Priority:    priority,
		GroupID:     groupID,
		MsgID:       msgID,
	}

	if err := db.DB.Create(issue).Error; err != nil {
		return nil, fmt.Errorf("create issue: %w", err)
	}

	slog.Info("issue created", "id", issue.ID, "title", title, "reporter", reporter)
	return issue, nil
}

func (s *IssueService) GetByID(id uint) (*db.Issue, error) {
	var issue db.Issue
	if err := db.DB.First(&issue, id).Error; err != nil {
		return nil, fmt.Errorf("find issue: %w", err)
	}
	return &issue, nil
}

func (s *IssueService) List(status string) ([]db.Issue, error) {
	var issues []db.Issue
	query := db.DB.Order("created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&issues).Error; err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	return issues, nil
}

func (s *IssueService) UpdateStatus(id uint, status, assignee string) (*db.Issue, error) {
	issue, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := issue.Status
	updates := map[string]interface{}{"status": status}
	if assignee != "" {
		updates["assignee"] = assignee
	}

	if err := db.DB.Model(issue).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("update issue: %w", err)
	}

	issue.Status = status
	if assignee != "" {
		issue.Assignee = assignee
	}

	if status == "resolved" && oldStatus != "resolved" && s.wework != nil {
		go s.notifyCompletion(issue)
	}

	slog.Info("issue status updated", "id", id, "from", oldStatus, "to", status)
	return issue, nil
}

func (s *IssueService) Assign(id uint, assignee string) (*db.Issue, error) {
	issue, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if err := db.DB.Model(issue).Update("assignee", assignee).Error; err != nil {
		return nil, fmt.Errorf("assign issue: %w", err)
	}

	issue.Assignee = assignee
	slog.Info("issue assigned", "id", id, "assignee", assignee)
	return issue, nil
}

func (s *IssueService) Delete(id uint) error {
	if err := db.DB.Delete(&db.Issue{}, id).Error; err != nil {
		return fmt.Errorf("delete issue: %w", err)
	}
	return nil
}

func (s *IssueService) notifyCompletion(issue *db.Issue) {
	if s.wework == nil {
		return
	}

	title := db.GetConfig("notification.issue_completed_title")
	if title == "" {
		title = "问题已解决"
	}
	tmpl := db.GetConfig("notification.issue_completed_template")
	if tmpl == "" {
		tmpl = "您好，您反馈的问题「%s」已处理完成，请确认。\n\n问题描述：%s\n处理人：%s"
	}

	msg := fmt.Sprintf(tmpl, issue.Title, issue.Description, issue.Assignee)

	var target string
	if issue.GroupID != "" {
		target = issue.GroupID
	} else {
		target = issue.Reporter
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.wework.SendMarkdown(ctx, target, msg); err != nil {
		slog.Error("notify completion failed", "issue_id", issue.ID, "error", err)
		return
	}

	db.DB.Model(issue).Update("notified", true)
	slog.Info("notified issue completion", "id", issue.ID, "target", target)
}
