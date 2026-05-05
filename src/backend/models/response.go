package models

import "github.com/gin-gonic/gin"

// 统一错误码定义
const (
	CodeSuccess = 200
	CodeBadRequest = 400
	CodeUnauthorized = 401
	CodeForbidden = 403
	CodeNotFound = 404
	CodeInternalError = 500

	// 业务错误码 1000+
	CodeUserAlreadyExists = 1001
	CodeUserNotFound = 1002
	CodeWrongPassword = 1003
	CodeInvalidToken = 1004
	CodeTokenExpired = 1005
	CodeRepositoryAlreadyExists = 2001
	CodeRepositoryNotFound = 2002
	CodePermissionDenied = 2003
)

// Response 统一API响应结构
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code: CodeSuccess,
		Msg:  "操作成功",
		Data: data,
	})
}

// SuccessWithMsg 成功响应带自定义消息
func SuccessWithMsg(c *gin.Context, msg string, data interface{}) {
	c.JSON(200, Response{
		Code: CodeSuccess,
		Msg:  msg,
		Data: data,
	})
}

// Fail 失败响应
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(getHttpStatus(code), Response{
		Code: code,
		Msg:  msg,
	})
}

// FailWithData 失败响应带数据
func FailWithData(c *gin.Context, code int, msg string, data interface{}) {
	c.JSON(getHttpStatus(code), Response{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

// getHttpStatus 根据错误码获取对应的HTTP状态码
func getHttpStatus(code int) int {
	switch code {
	case CodeSuccess:
		return 200
	case CodeBadRequest, CodeUserAlreadyExists, CodeRepositoryAlreadyExists:
		return 400
	case CodeUnauthorized, CodeInvalidToken, CodeTokenExpired, CodeWrongPassword:
		return 401
	case CodeForbidden, CodePermissionDenied:
		return 403
	case CodeNotFound, CodeUserNotFound, CodeRepositoryNotFound:
		return 404
	case CodeInternalError:
		return 500
	default:
		return 500
	}
}