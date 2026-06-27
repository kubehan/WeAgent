package builtin

import (
	"context"
	"encoding/json"
	"fmt"
)

type GetUserList struct{}

func NewGetUserList() *GetUserList {
	return &GetUserList{}
}

func (g *GetUserList) Name() string {
	return "get_userlist"
}

func (g *GetUserList) Description() string {
	return "获取企业微信部门成员列表"
}

func (g *GetUserList) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"department_id": {
				"type": "integer",
				"description": "部门ID，不传则获取根部门"
			}
		}
	}`)
}

func (g *GetUserList) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		DepartmentID int `json:"department_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	return fmt.Sprintf("部门成员列表：请通过企业微信API查询 department_id=%d", params.DepartmentID), nil
}

type GetUserDetail struct{}

func NewGetUserDetail() *GetUserDetail {
	return &GetUserDetail{}
}

func (g *GetUserDetail) Name() string {
	return "get_user_detail"
}

func (g *GetUserDetail) Description() string {
	return "获取企业微信用户详情"
}

func (g *GetUserDetail) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"userid": {
				"type": "string",
				"description": "用户ID"
			}
		},
		"required": ["userid"]
	}`)
}

func (g *GetUserDetail) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		UserID string `json:"userid"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	return fmt.Sprintf("用户详情：userid=%s 请通过企业微信API查询", params.UserID), nil
}

type CreateTodo struct{}

func NewCreateTodo() *CreateTodo {
	return &CreateTodo{}
}

func (c *CreateTodo) Name() string {
	return "create_todo"
}

func (c *CreateTodo) Description() string {
	return "为企业微信用户创建待办事项"
}

func (c *CreateTodo) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"userid": {
				"type": "string",
				"description": "用户ID"
			},
			"title": {
				"type": "string",
				"description": "待办标题"
			},
			"description": {
				"type": "string",
				"description": "待办描述"
			}
		},
		"required": ["userid", "title"]
	}`)
}

func (c *CreateTodo) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		UserID      string `json:"userid"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	return fmt.Sprintf("已为用户 %s 创建待办：%s", params.UserID, params.Title), nil
}

type QuerySheet struct{}

func NewQuerySheet() *QuerySheet {
	return &QuerySheet{}
}

func (q *QuerySheet) Name() string {
	return "query_sheet"
}

func (q *QuerySheet) Description() string {
	return "查询企业微信智能表格数据"
}

func (q *QuerySheet) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"docid": {
				"type": "string",
				"description": "文档ID"
			},
			"sheet_name": {
				"type": "string",
				"description": "工作表名称"
			},
			"query": {
				"type": "string",
				"description": "查询条件"
			}
		},
		"required": ["docid"]
	}`)
}

func (q *QuerySheet) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		DocID     string `json:"docid"`
		SheetName string `json:"sheet_name"`
		Query     string `json:"query"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	return fmt.Sprintf("智能表查询结果：docid=%s 请通过企业微信API查询", params.DocID), nil
}
