package shared

import "time"

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginatedData 分页数据包装
type PaginatedData struct {
	Items    interface{} `json:"items"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// ErrorResponse 错误响应（无 data 字段）
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// 预定义 HTTP 消息
const (
	MsgOK = "ok"
)

// NewSuccess 创建成功响应
func NewSuccess(data interface{}) *Response {
	return &Response{Code: 0, Message: MsgOK, Data: data}
}

// NewPaginated 创建分页响应
func NewPaginated(items interface{}, total int64, page, pageSize int) *Response {
	return &Response{
		Code:    0,
		Message: MsgOK,
		Data: &PaginatedData{
			Items:    items,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	}
}

// NewError 创建错误响应
func NewError(code int, message string) *ErrorResponse {
	return &ErrorResponse{Code: code, Message: message}
}

// StrPtr 辅助函数
func StrPtr(s string) *string {
	return &s
}

// TimePtr 辅助函数
func TimePtr(t time.Time) *time.Time {
	return &t
}

// IntPtr 辅助函数
func IntPtr(i int) *int {
	return &i
}
