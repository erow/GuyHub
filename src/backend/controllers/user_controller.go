package controllers

import (
	"net/http"
	"strings"
	"time"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/guyhub/guyhub-backend/models"
	"github.com/guyhub/guyhub-backend/utils"
)

// UserController 用户控制器
type UserController struct {
	DB *gorm.DB
}

// NewUserController 创建用户控制器实例
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{DB: db}
}

// RegisterRequest 注册请求体
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=32"`
	Avatar   string `json:"avatar"`
}

// LoginRequest 登录请求体
type LoginRequest struct {
	Account  string `json:"account" binding:"required"` // 支持用户名或邮箱登录
	Password string `json:"password" binding:"required"`
}

// RefreshTokenRequest 刷新令牌请求体
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Register 用户注册接口
func (uc *UserController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	// 检查用户名是否已存在
	var existingUser models.User
	if err := uc.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "用户名已被注册",
		})
		return
	}

	// 检查邮箱是否已存在
	if err := uc.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "邮箱已被注册",
		})
		return
	}

	// 创建用户
	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Avatar:   req.Avatar,
	}
	if err := user.SetPassword(req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "密码加密失败",
		})
		return
	}

	if err := uc.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "用户创建失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册成功",
		"data": gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"avatar":     user.Avatar,
			"created_at": user.CreatedAt,
		},
	})
}

// Login 用户登录接口
func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	// 根据用户名或邮箱查找用户
	var user models.User
	if err := uc.DB.Where("username = ? OR email = ?", req.Account, req.Account).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "账号或密码错误",
		})
		return
	}

	// 校验用户状态
	if user.Status != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "账号已被禁用或删除",
		})
		return
	}

	// 校验密码
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "账号或密码错误",
		})
		return
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	uc.DB.Save(&user)

	// 生成令牌
	accessToken, refreshToken, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "生成令牌失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "登录成功",
		"data": gin.H{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"user": gin.H{
				"id":            user.ID,
				"username":      user.Username,
				"email":         user.Email,
				"avatar":        user.Avatar,
				"last_login_at": user.LastLoginAt,
			},
		},
	})
}

// RefreshToken 刷新令牌接口
func (uc *UserController) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	// 解析刷新令牌
	claims, err := utils.ParseToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "无效的刷新令牌",
		})
		return
	}

	// 查找用户
	var user models.User
	if err := uc.DB.First(&user, claims.UserID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "用户不存在",
		})
		return
	}

	// 校验用户状态
	if user.Status != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "账号已被禁用或删除",
		})
		return
	}

	// 生成新的令牌
	newAccessToken, newRefreshToken, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "生成新令牌失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "令牌刷新成功",
		"data": gin.H{
			"access_token":  newAccessToken,
			"refresh_token": newRefreshToken,
		},
	})
}

// Logout 退出登录接口
func (uc *UserController) Logout(c *gin.Context) {
	// 从Header获取令牌
	authHeader := c.Request.Header.Get("Authorization")
	parts := strings.SplitN(authHeader, " ", 2)
	token := parts[1]

	// 将令牌加入黑名单，过期时间为24小时（和JWT有效期一致）
	err := utils.AddTokenToBlacklist(token, 24)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "退出登录失败: " + err.Error(),
		})
		return
	}

	userID := c.GetUint("user_id")
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "退出登录成功",
		"data": gin.H{
			"user_id": userID,
		},
	})
}

// GetCurrentUser 获取当前用户信息接口
func (uc *UserController) GetCurrentUser(c *gin.Context) {
	userID := c.GetUint("user_id")
	
	var user models.User
	if err := uc.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取用户信息成功",
		"data": gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"avatar":     user.Avatar,
			"bio":        user.Bio,
			"is_verified": user.IsVerified,
			"created_at": user.CreatedAt,
			"last_login_at": user.LastLoginAt,
		},
	})
}

// UpdateUserRequest 更新用户信息请求体
type UpdateUserRequest struct {
	Username string `json:"username" binding:"omitempty,min=3,max=20"`
	Avatar   string `json:"avatar" binding:"omitempty,url"`
	Bio      string `json:"bio" binding:"omitempty,max=200"`
}

// UpdateUser 更新用户基本信息接口
func (uc *UserController) UpdateUser(c *gin.Context) {
	userID := c.GetUint("user_id")
	
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}
	
	// 检查用户名是否已被其他用户使用
	if req.Username != "" {
		var existingUser models.User
		if err := uc.DB.Where("username = ? AND id != ?", req.Username, userID).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "用户名已被使用",
			})
			return
		}
	}
	
	// 更新用户信息
	updateData := make(map[string]interface{})
	if req.Username != "" {
		updateData["username"] = req.Username
	}
	if req.Avatar != "" {
		updateData["avatar"] = req.Avatar
	}
	if req.Bio != "" {
		updateData["bio"] = req.Bio
	}
	
	if err := uc.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新用户信息失败: " + err.Error(),
		})
		return
	}
	
	// 返回更新后的用户信息
	var updatedUser models.User
	uc.DB.First(&updatedUser, userID)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "更新用户信息成功",
		"data": gin.H{
			"id":         updatedUser.ID,
			"username":   updatedUser.Username,
			"email":      updatedUser.Email,
			"avatar":     updatedUser.Avatar,
			"bio":        updatedUser.Bio,
			"is_verified": updatedUser.IsVerified,
		},
	})
}

// ChangePasswordRequest 修改密码请求体
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required,min=6,max=32"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=32"`
}

// ChangePassword 修改密码接口
func (uc *UserController) ChangePassword(c *gin.Context) {
	userID := c.GetUint("user_id")
	
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}
	
	// 查找用户
	var user models.User
	if err := uc.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}
	
	// 校验旧密码
	if !user.CheckPassword(req.OldPassword) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "旧密码错误",
		})
		return
	}
	
	// 设置新密码
	if err := user.SetPassword(req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "密码加密失败",
		})
		return
	}
	
	// 保存更新
	if err := uc.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "修改密码失败: " + err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "修改密码成功",
	})
}

// SendEmailVerifyCodeRequest 发送邮箱验证码请求体
type SendEmailVerifyCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// SendEmailVerifyCode 发送邮箱验证码接口
func (uc *UserController) SendEmailVerifyCode(c *gin.Context) {
	var req SendEmailVerifyCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	// 检查邮箱是否已被其他用户验证
	var existingUser models.User
	if err := uc.DB.Where("email = ? AND is_verified = ?", req.Email, true).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "该邮箱已被其他用户绑定",
		})
		return
	}

	// 生成6位验证码
	code := utils.GenerateVerifyCode()

	// 存储验证码到Redis，有效期5分钟
	err := utils.SaveVerifyCode(req.Email, code, 5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "生成验证码失败: " + err.Error(),
		})
		return
	}

	// 发送邮件
	err = utils.SendVerifyCode(req.Email, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "验证码发送失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "验证码发送成功",
		"data": gin.H{
			"expires_in": 300,
		},
	})
}

// VerifyEmailRequest 验证邮箱请求体
type VerifyEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// VerifyEmail 验证邮箱接口
func (uc *UserController) VerifyEmail(c *gin.Context) {
	userID := c.GetUint("user_id")
	
	var req VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}
	
	// 查找有效的验证码
	var verifyCode models.EmailVerifyCode
	if err := uc.DB.Where("user_id = ? AND email = ? AND code = ? AND expires_at > ?", userID, req.Email, req.Code, time.Now()).First(&verifyCode).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "验证码错误或已过期",
		})
		return
	}
	
	// 更新用户邮箱和验证状态
	updateData := map[string]interface{}{
		"email":       req.Email,
		"is_verified": true,
	}
	
	if err := uc.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "邮箱验证失败: " + err.Error(),
		})
		return
	}
	
	// 删除已使用的验证码
	uc.DB.Delete(&verifyCode)
	
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "邮箱验证成功",
	})
}
