package collection

import "errors"

var (
	// ErrCollectionInProgress 采集正在进行中
	ErrCollectionInProgress = errors.New("采集正在进行中")

	// ErrCollectorKeyNotSet 采集器 Key 未配置
	ErrCollectorKeyNotSet = errors.New("采集器 Key 未配置")
)
