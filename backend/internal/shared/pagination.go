package shared

// Pagination 通用分页参数
type Pagination struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}
