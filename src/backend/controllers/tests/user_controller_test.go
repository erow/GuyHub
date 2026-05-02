package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/guyhub/guyhub-backend/controllers"
	"github.com/guyhub/guyhub-backend/models"
	"github.com/guyhub/guyhub-backend/middlewares"
	"github.com/guyhub/guyhub-backend/utils"
)

// MockDB 模拟数据库
func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	return db
}

func init() {
	// 初始化Redis用于测试
	utils.InitRedis(utils.RedisConfig{
		Host:     "localhost",
		Port:     6380,
		Password: "",
		DB:       1, // 使用DB 1作为测试库
	})
}

// TestUserController_Register 测试用户注册接口
func TestUserController_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB()
	controller := controllers.NewUserController(db)

	r := gin.Default()
	r.POST("/api/user/register", controller.Register)

	// 测试正常注册
	t.Run("valid registration", func(t *testing.T) {
		reqBody := controllers.RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/user/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
	})

	// 测试重复用户名
	t.Run("duplicate username", func(t *testing.T) {
		// 先创建用户
		user := models.User{Username: "testuser2", Email: "test2@example.com"}
		user.SetPassword("password123")
		db.Create(&user)

		reqBody := controllers.RegisterRequest{
			Username: "testuser2",
			Email:    "test3@example.com",
			Password: "password123",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/user/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
	})
}

// TestUserController_Login 测试用户登录接口
func TestUserController_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB()
	controller := controllers.NewUserController(db)

	// 创建测试用户
	user := models.User{Username: "loginuser", Email: "login@example.com", Status: 1}
	user.SetPassword("password123")
	db.Create(&user)

	r := gin.Default()
	r.POST("/api/user/login", controller.Login)

	t.Run("valid login with username", func(t *testing.T) {
		reqBody := controllers.LoginRequest{
			Account:  "loginuser",
			Password: "password123",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/user/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.NotNil(t, response["data"].(map[string]interface{})["access_token"])
	})

	t.Run("invalid password", func(t *testing.T) {
		reqBody := controllers.LoginRequest{
			Account:  "loginuser",
			Password: "wrongpassword",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/user/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestUserController_GetCurrentUser 测试获取当前用户信息接口
func TestUserController_GetCurrentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB()
	controller := controllers.NewUserController(db)

	// 创建测试用户
	user := models.User{Username: "currentuser", Email: "current@example.com", Status: 1}
	user.SetPassword("password123")
	db.Create(&user)

	// 生成测试token
	accessToken, _, _ := utils.GenerateToken(user.ID, user.Username)

	r := gin.Default()
	r.Use(middlewares.JWTAuth())
	r.GET("/api/user/me", controller.GetCurrentUser)

	t.Run("get current user with valid token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/user/me", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "currentuser", response["data"].(map[string]interface{})["username"])
	})
}
