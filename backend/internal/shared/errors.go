package shared

// 错误码定义
const (
	CodeSuccess            = 0
	CodeBadRequest         = 1001
	CodeNotFound           = 1002
	CodeCollectionRunning  = 2001
	CodeBriefInProgress    = 2001 // alias for brief-in-progress, same conflict semantics
	CodeCollectorKeyNotSet = 2002
	CodeCollectionNotFound = 2003
	CodeDBError            = 5001
	CodeExternalAPIError   = 5002
	CodeInternalError      = 5000
)
