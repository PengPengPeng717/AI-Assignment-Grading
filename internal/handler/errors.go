package handler

import "errors"

var (
	// ErrMissingImage 缺少图片参数
	ErrMissingImage = errors.New("必须提供图片URL或Base64编码")
	// ErrJobNotFound 作业不存在
	ErrJobNotFound = errors.New("作业不存在")
	// ErrInvalidRequest 请求参数无效
	ErrInvalidRequest = errors.New("请求参数无效")
)
