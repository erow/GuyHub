package controllers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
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

var (
	True  = true
	False = false
)

func init() {
	// 初始化Redis用于测试
	utils.InitRedis(utils.RedisConfig{
		Host:     "localhost",
		Port:     6380,
		Password: "",
		DB:       1, // 使用DB 1作为测试库
	})
}

// 重写setupTestDB以支持仓库相关模型迁移
func setupRepositoryTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{}, &models.Repository{}, &models.RepositoryMember{}, &models.RepositoryStar{}, &models.RepositoryFork{})
	return db
}

// TestRepositoryController_CreateRepository 测试创建仓库接口
func TestRepositoryController_CreateRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "repouser", Email: "repo@example.com", Status: 1}
	testUser.SetPassword("password123")
	db.Create(&testUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.POST("/create", controller.CreateRepository)

	// 测试场景1: 正常创建公共仓库
	t.Run("valid create public repository", func(t *testing.T) {
		reqBody := controllers.CreateRepositoryRequest{
			Name:        "test-repo",
			Description: "This is a test public repository",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "test-repo", response["data"].(map[string]interface{})["name"])
		assert.Equal(t, true, response["data"].(map[string]interface{})["is_public"])
	})

	// 测试场景2: 正常创建私有仓库
	t.Run("valid create private repository", func(t *testing.T) {
		reqBody := controllers.CreateRepositoryRequest{
			Name:        "test-private-repo",
			Description: "This is a test private repository",
			IsPublic:    &False,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, false, response["data"].(map[string]interface{})["is_public"])
	})

	// 测试场景3: 参数错误 - 缺少仓库名称
	t.Run("invalid request missing name", func(t *testing.T) {
		reqBody := controllers.CreateRepositoryRequest{
			Description: "Missing name",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
	})

	// 测试场景4: 参数错误 - 仓库名称过长
	t.Run("invalid request name too long", func(t *testing.T) {
		longName := string(make([]byte, 101))
		reqBody := controllers.CreateRepositoryRequest{
			Name:        longName,
			Description: "Name is too long",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
	})

	// 测试场景5: 重复仓库名称
	t.Run("duplicate repository name for same user", func(t *testing.T) {
		// 先创建同名仓库
		existingRepo := models.Repository{
			UserID:   testUser.ID,
			Name:     "duplicate-repo",
			IsPublic: &True,
		}
		db.Create(&existingRepo)

		reqBody := controllers.CreateRepositoryRequest{
			Name:        "duplicate-repo",
			Description: "Duplicate name",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
		assert.Equal(t, "你已存在同名仓库", response["msg"])
	})

	// 测试场景6: 未授权访问 - 无Token
	t.Run("unauthorized access without token", func(t *testing.T) {
		reqBody := controllers.CreateRepositoryRequest{
			Name:        "unauthorized-repo",
			Description: "Should not be created",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试场景7: 未授权访问 - 无效Token
	t.Run("unauthorized access with invalid token", func(t *testing.T) {
		reqBody := controllers.CreateRepositoryRequest{
			Name:        "invalid-token-repo",
			Description: "Should not be created",
			IsPublic:    &True,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer invalid-token-12345")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_StarRepository 测试星标仓库接口
func TestRepositoryController_StarRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "staruser", Email: "star@example.com", Status: 1}
	testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户（用于私有仓库测试）
	otherUser := models.User{Username: "otheruser", Email: "other@example.com", Status: 1}
	otherUser.SetPassword("password123")
	db.Create(&otherUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建测试公开仓库
	publicRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "public-star-repo",
		IsPublic: &True,
	}
	db.Create(&publicRepo)

	// 创建测试私有仓库
	privateRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "private-star-repo",
		IsPublic: &False,
	}
	db.Create(&privateRepo)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.POST("/:id/star", controller.StarRepository)

	// 测试场景1: 正常星标公开仓库
	t.Run("valid star public repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "星标成功", response["msg"])

		// 验证数据库中星标记录存在
		var star models.RepositoryStar
		err := db.Where("repository_id = ? AND user_id = ?", publicRepo.ID, testUser.ID).First(&star).Error
		assert.NoError(t, err)
	})

	// 测试场景2: 重复星标同一仓库
	t.Run("duplicate star same repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
		assert.Equal(t, "你已经星标过该仓库", response["msg"])
	})

	// 测试场景3: 星标不存在的仓库
	t.Run("star non-existent repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/9999/star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景4: 无权限星标私有仓库
	t.Run("star private repository without permission", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(privateRepo.ID)+"/star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限访问该仓库", response["msg"])
	})

	// 测试场景5: 未授权访问 - 无Token
	t.Run("star repository without token", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/star", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_UnstarRepository 测试取消星标仓库接口
func TestRepositoryController_UnstarRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "unstaruser", Email: "unstar@example.com", Status: 1}
	testUser.SetPassword("password123")
	db.Create(&testUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建测试公开仓库
	publicRepo := models.Repository{
		UserID:   testUser.ID,
		Name:     "public-unstar-repo",
		IsPublic: &True,
	}
	db.Create(&publicRepo)

	// 预先创建星标记录
	star := models.RepositoryStar{
		RepositoryID: publicRepo.ID,
		UserID:       testUser.ID,
	}
	db.Create(&star)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.POST("/:id/unstar", controller.UnstarRepository)

	// 测试场景1: 正常取消星标仓库
	t.Run("valid unstar repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/unstar", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "取消星标成功", response["msg"])

		// 验证数据库中星标记录已删除
		var star models.RepositoryStar
		err := db.Where("repository_id = ? AND user_id = ?", publicRepo.ID, testUser.ID).First(&star).Error
		assert.Error(t, err)
	})

	// 测试场景2: 取消未星标仓库的星标
	t.Run("unstar repository not starred", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/unstar", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
		assert.Equal(t, "你还未星标该仓库", response["msg"])
	})

	// 测试场景3: 取消不存在的仓库的星标
	t.Run("unstar non-existent repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/9999/unstar", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景4: 未授权访问 - 无Token
	t.Run("unstar repository without token", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/unstar", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_ForkRepository 测试Fork仓库接口
func TestRepositoryController_ForkRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "forkuser", Email: "fork@example.com", Status: 1}
	testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户（仓库所有者）
	repoOwner := models.User{Username: "repoowner", Email: "owner@example.com", Status: 1}
	repoOwner.SetPassword("password123")
	db.Create(&repoOwner)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建测试公开仓库
	publicRepo := models.Repository{
		UserID:   repoOwner.ID,
		Name:     "public-fork-repo",
		Description: "Test public repo for fork",
		IsPublic: &True,
	}
	db.Create(&publicRepo)

	// 创建测试私有仓库
	privateRepo := models.Repository{
		UserID:   repoOwner.ID,
		Name:     "private-fork-repo",
		Description: "Test private repo for fork",
		IsPublic: &False,
	}
	db.Create(&privateRepo)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.POST("/:id/fork", controller.ForkRepository)

	// 测试场景1: 正常Fork公开仓库
	t.Run("valid fork public repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/fork", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "Fork成功", response["msg"])
		assert.Equal(t, publicRepo.Name, response["data"].(map[string]interface{})["name"])
		assert.Equal(t, float64(testUser.ID), response["data"].(map[string]interface{})["user_id"])

		// 验证Fork记录存在
		var forkRecord models.RepositoryFork
		err := db.Where("original_repo_id = ? AND user_id = ?", publicRepo.ID, testUser.ID).First(&forkRecord).Error
		assert.NoError(t, err)

		// 验证新仓库存在
		var forkedRepo models.Repository
		err = db.Where("id = ?", forkRecord.ForkedRepoID).First(&forkedRepo).Error
		assert.NoError(t, err)
		assert.Equal(t, testUser.ID, forkedRepo.UserID)
		assert.Equal(t, publicRepo.Name, forkedRepo.Name)
	})

	// 测试场景2: 重复Fork同一仓库
	t.Run("duplicate fork same repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/fork", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
		assert.Equal(t, "你已经Fork过该仓库", response["msg"])
	})

	// 测试场景3: Fork不存在的仓库
	t.Run("fork non-existent repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/9999/fork", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "原始仓库不存在", response["msg"])
	})

	// 测试场景4: 无权限Fork私有仓库
	t.Run("fork private repository without permission", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(privateRepo.ID)+"/fork", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限访问该仓库", response["msg"])
	})

	// 测试场景5: 未授权访问 - 无Token
	t.Run("fork repository without token", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/fork", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
