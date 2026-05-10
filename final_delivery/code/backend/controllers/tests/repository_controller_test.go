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
	_ = utils.InitRedis(utils.RedisConfig{
		Host:     "localhost",
		Port:     6380,
		Password: "",
		DB:       1, // 使用DB 1作为测试库
	})
}

// 重写setupTestDB以支持仓库相关模型迁移
func setupRepositoryTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	_ = db.AutoMigrate(&models.User{}, &models.Repository{}, &models.RepositoryMember{}, &models.RepositoryStar{}, &models.RepositoryFork{})
	return db
}

// setupTestRouter 初始化测试路由
func setupTestRouter(db *gorm.DB) (*gin.Engine, *controllers.RepositoryController) {
	gin.SetMode(gin.TestMode)
	controller := controllers.NewRepositoryController(db)
	r := gin.Default()
	return r, controller
}

// createTestUser 创建测试用户
func createTestUser(db *gorm.DB, username, email string) *models.User {
	user := &models.User{
		Username: username,
		Email:    email,
		Status:   1,
	}
	_ = user.SetPassword("password123")
	db.Create(user)
	return user
}

// generateTestToken 生成测试JWT令牌
func generateTestToken(userID uint, username string) string {
	token, _, _ := utils.GenerateToken(userID, username)
	return token
}

// createTestRepository 创建测试仓库
func createTestRepository(db *gorm.DB, userID uint, name string, isPublic *bool) *models.Repository {
	repo := &models.Repository{
		UserID:      userID,
		Name:        name,
		Description: "Test repository",
		IsPublic:    isPublic,
	}
	db.Create(repo)
	return repo
}

// addTestStar 给仓库添加Star
func addTestStar(db *gorm.DB, userID uint, repoID uint) {
	star := &models.RepositoryStar{
		UserID: userID,
		RepositoryID: repoID,
	}
	db.Create(star)
}

// TestRepositoryController_CreateRepository 测试创建仓库接口
func TestRepositoryController_CreateRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "repouser", Email: "repo@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(2001), response["code"])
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
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户（用于私有仓库测试）
	otherUser := models.User{Username: "otheruser", Email: "other@example.com", Status: 1}
	_ = otherUser.SetPassword("password123")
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
	_ = testUser.SetPassword("password123")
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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

	// 测试场景5: 取消私有仓库的星标（有访问权限）
	t.Run("unstar private repository with access", func(t *testing.T) {
		// 创建私有仓库
		privateRepo := models.Repository{
			UserID:   testUser.ID,
			Name:     "private-unstar-repo",
			IsPublic: &False,
		}
		db.Create(&privateRepo)
		// 添加用户为仓库成员（所有者）
		member := models.RepositoryMember{
			RepositoryID: privateRepo.ID,
			UserID:       testUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&member)
		// 添加星标记录
		star := models.RepositoryStar{
			RepositoryID: privateRepo.ID,
			UserID:       testUser.ID,
		}
		db.Create(&star)

		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(privateRepo.ID)+"/unstar", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "取消星标成功", response["msg"])
	})
}

// TestRepositoryController_ForkRepository 测试Fork仓库接口
func TestRepositoryController_ForkRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "forkuser", Email: "fork@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户（仓库所有者）
	repoOwner := models.User{Username: "repoowner", Email: "owner@example.com", Status: 1}
	_ = repoOwner.SetPassword("password123")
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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
		_ = json.Unmarshal(w.Body.Bytes(), &response)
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

	// 测试场景6: 用户已存在同名仓库
	t.Run("fork repository with duplicate name", func(t *testing.T) {
		// 创建一个新的公开仓库，避免和之前Fork过的仓库重复
		newPublicRepo := models.Repository{
			UserID:   repoOwner.ID,
			Name:     "new-public-fork-repo",
			IsPublic: &True,
		}
		db.Create(&newPublicRepo)

		// 先在用户下创建一个和newPublicRepo同名的仓库
		duplicateRepo := models.Repository{
			UserID:   testUser.ID,
			Name:     newPublicRepo.Name,
			IsPublic: &True,
		}
		db.Create(&duplicateRepo)

		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(newPublicRepo.ID)+"/fork", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
		assert.Equal(t, "你已存在同名仓库，请先重命名或删除", response["msg"])
	})
}

// TestRepositoryController_GetRepositoryList 测试查询仓库列表接口
func TestRepositoryController_GetRepositoryList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "listuser", Email: "list@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建多个测试仓库
	for i := 0; i < 15; i++ {
		repo := models.Repository{
			UserID:   testUser.ID,
			Name:     fmt.Sprintf("test-repo-%d", i),
			IsPublic: &True,
		}
		db.Create(&repo)
	}

	// 创建一个私有仓库
	privateRepo := models.Repository{
		UserID:   testUser.ID,
		Name:     "private-repo",
		IsPublic: &False,
	}
	db.Create(&privateRepo)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.GET("/list", controller.GetRepositoryList)

	// 测试场景1: 查询个人仓库列表第一页（10条）
	t.Run("get personal repository list page 1", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/list?type=personal&page=1&page_size=10", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		data := response["data"].(map[string]interface{})
		assert.Equal(t, float64(16), data["total"]) // 15 public + 1 private
		assert.Equal(t, float64(1), data["page"])
		assert.Equal(t, float64(10), data["page_size"])
		assert.Len(t, data["list"].([]interface{}), 10)
	})

	// 测试场景2: 查询公开仓库列表
	t.Run("get public repository list", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/list?type=public&page=1&page_size=20", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		data := response["data"].(map[string]interface{})
		assert.Equal(t, float64(15), data["total"]) // only 15 public
		assert.Len(t, data["list"].([]interface{}), 15)
	})

	// 测试场景3: 参数错误（非法type）
	t.Run("invalid type parameter", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/list?type=invalid&page=1&page_size=10", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(400), response["code"])
	})

	// 测试场景4: 未授权访问
	t.Run("unauthorized access without token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/list?type=personal&page=1&page_size=10", nil)
		// No auth header
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_GetRepositoryDetail 测试查询仓库详情接口
func TestRepositoryController_GetRepositoryDetail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "detailuser", Email: "detail@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户
	otherUser := models.User{Username: "otherdetail", Email: "other@example.com", Status: 1}
	_ = otherUser.SetPassword("password123")
	db.Create(&otherUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建公开仓库
	publicRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "public-detail-repo",
		Description: "Public repo for detail test",
		IsPublic: &True,
	}
	db.Create(&publicRepo)

	// 创建私有仓库
	privateRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "private-detail-repo",
		Description: "Private repo for detail test",
		IsPublic: &False,
	}
	db.Create(&privateRepo)

	// 添加测试用户为私有仓库成员
	member := models.RepositoryMember{
		RepositoryID: privateRepo.ID,
		UserID:       testUser.ID,
		Role:         models.RepoRoleDeveloper,
	}
	db.Create(&member)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.GET("/:id", controller.GetRepositoryDetail)

	// 测试场景1: 正常查询公开仓库详情
	t.Run("get public repository detail", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/"+fmt.Sprint(publicRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		data := response["data"].(map[string]interface{})
		repo := data["repository"].(map[string]interface{})
		assert.Equal(t, publicRepo.Name, repo["name"])
		assert.Equal(t, true, repo["is_public"])
	})

	// 测试场景2: 正常查询有权限的私有仓库详情
	t.Run("get private repository detail with permission", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/"+fmt.Sprint(privateRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
	})

	// 测试场景3: 查询不存在的仓库
	t.Run("get non-existent repository detail", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/9999", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(2002), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景4: 未授权访问（无Token）
	t.Run("get repository detail without token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/"+fmt.Sprint(publicRepo.ID), nil)
		// No auth header
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_UpdateRepository 测试更新仓库信息接口
func TestRepositoryController_UpdateRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "updateuser", Email: "update@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户
	otherUser := models.User{Username: "otherupdate", Email: "other@example.com", Status: 1}
	_ = otherUser.SetPassword("password123")
	db.Create(&otherUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建用户自己的仓库
	userRepo := models.Repository{
		UserID:   testUser.ID,
		Name:     "original-repo",
		Description: "Original description",
		IsPublic: &True,
	}
	db.Create(&userRepo)

	// 添加用户为自己仓库的所有者
	ownerMember := models.RepositoryMember{
		RepositoryID: userRepo.ID,
		UserID:       testUser.ID,
		Role:         models.RepoRoleOwner,
	}
	db.Create(&ownerMember)

	// 创建他人的仓库
	otherRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "other-repo",
		IsPublic: &True,
	}
	db.Create(&otherRepo)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.PUT("/:id", controller.UpdateRepository)

	// 测试场景1: 正常更新自己的仓库信息
	t.Run("update own repository successfully", func(t *testing.T) {
		newName := "updated-repo-name"
		newDesc := "Updated description"
		newIsPublic := false
		reqBody := controllers.UpdateRepositoryRequest{
			Name:        newName,
			Description: newDesc,
			IsPublic:    &newIsPublic,
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("PUT", "/api/repo/"+fmt.Sprint(userRepo.ID), bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		repo := response["data"].(map[string]interface{})
		assert.Equal(t, newName, repo["name"])
		assert.Equal(t, newDesc, repo["description"])
		assert.Equal(t, newIsPublic, repo["is_public"])
	})

	// 测试场景2: 更新不存在的仓库
	t.Run("update non-existent repository", func(t *testing.T) {
		reqBody := controllers.UpdateRepositoryRequest{
			Name: "non-existent-repo",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("PUT", "/api/repo/9999", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景3: 无权限更新他人仓库
	t.Run("update other user's repository without permission", func(t *testing.T) {
		reqBody := controllers.UpdateRepositoryRequest{
			Name: "hacked-name",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("PUT", "/api/repo/"+fmt.Sprint(otherRepo.ID), bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限修改该仓库", response["msg"])
	})

	// 测试场景4: 未授权访问（无Token）
	t.Run("update repository without token", func(t *testing.T) {
		reqBody := controllers.UpdateRepositoryRequest{
			Name: "unauthorized-update",
		}
		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("PUT", "/api/repo/"+fmt.Sprint(userRepo.ID), bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		// No auth header
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_DeleteRepository 测试删除仓库接口
func TestRepositoryController_DeleteRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户（仓库所有者）
	ownerUser := models.User{Username: "deleteowner", Email: "deleteowner@example.com", Status: 1}
	_ = ownerUser.SetPassword("password123")
	db.Create(&ownerUser)

	// 创建另一个测试用户（无权限）
	normalUser := models.User{Username: "normaluser", Email: "normal@example.com", Status: 1}
	_ = normalUser.SetPassword("password123")
	db.Create(&normalUser)

	// 生成所有者的有效JWT token
	ownerToken, _, _ := utils.GenerateToken(ownerUser.ID, ownerUser.Username)
	// 生成普通用户的有效JWT token
	normalToken, _, _ := utils.GenerateToken(normalUser.ID, normalUser.Username)

	// 创建测试仓库（属于所有者）
	testRepo := models.Repository{
		UserID:   ownerUser.ID,
		Name:     "test-delete-repo",
		IsPublic: &True,
	}
	db.Create(&testRepo)
	// 添加所有者到仓库成员
	ownerMember := models.RepositoryMember{
		RepositoryID: testRepo.ID,
		UserID:       ownerUser.ID,
		Role:         models.RepoRoleOwner,
	}
	db.Create(&ownerMember)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.DELETE("/:id", controller.DeleteRepository)

	// 测试场景1: 正常删除自己的仓库
	t.Run("valid delete own repository", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(testRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+ownerToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "删除仓库成功", response["msg"])

		// 验证仓库已删除
		var repo models.Repository
		err := db.Where("id = ?", testRepo.ID).First(&repo).Error
		assert.Error(t, err)
		// 验证关联数据已删除
		var member models.RepositoryMember
		err = db.Where("repository_id = ?", testRepo.ID).First(&member).Error
		assert.Error(t, err)
	})

	// 测试场景2: 无权限删除他人仓库
	t.Run("delete other user's repository without permission", func(t *testing.T) {
		// 先重新创建仓库（因为上一个场景删除了）
		newRepo := models.Repository{
			UserID:   ownerUser.ID,
			Name:     "test-delete-repo-2",
			IsPublic: &True,
		}
		db.Create(&newRepo)
		ownerMemberNew := models.RepositoryMember{
			RepositoryID: newRepo.ID,
			UserID:       ownerUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&ownerMemberNew)

		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(newRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+normalToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限删除该仓库", response["msg"])
	})

	// 测试场景3: 删除不存在的仓库
	t.Run("delete non-existent repository", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/repo/9999", nil)
		req.Header.Set("Authorization", "Bearer "+ownerToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景4: 未授权访问 - 无Token
	t.Run("delete repository without token", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/repo/1", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试场景5: 删除有星标记录的仓库，验证星标也被删除
	t.Run("delete repository with star records", func(t *testing.T) {
		// 重新创建仓库
		repoWithStar := models.Repository{
			UserID:   ownerUser.ID,
			Name:     "repo-with-star",
			IsPublic: &True,
		}
		db.Create(&repoWithStar)
		ownerMemberStar := models.RepositoryMember{
			RepositoryID: repoWithStar.ID,
			UserID:       ownerUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&ownerMemberStar)
		// 添加星标记录
		star := models.RepositoryStar{
			RepositoryID: repoWithStar.ID,
			UserID:       normalUser.ID,
		}
		db.Create(&star)

		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(repoWithStar.ID), nil)
		req.Header.Set("Authorization", "Bearer "+ownerToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 验证星标已删除
		var deletedStar models.RepositoryStar
		err := db.Where("repository_id = ?", repoWithStar.ID).First(&deletedStar).Error
		assert.Error(t, err)
	})

	// 测试场景6: 删除有Fork关联的仓库，验证Fork关联也被删除
	t.Run("delete repository with fork relations", func(t *testing.T) {
		// 重新创建原仓库
		originalRepo := models.Repository{
			UserID:   ownerUser.ID,
			Name:     "original-repo",
			IsPublic: &True,
		}
		db.Create(&originalRepo)
		ownerMemberFork := models.RepositoryMember{
			RepositoryID: originalRepo.ID,
			UserID:       ownerUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&ownerMemberFork)
		// 创建Fork记录：普通用户Fork了原仓库
		forkedRepo := models.Repository{
			UserID:   normalUser.ID,
			Name:     "original-repo",
			IsPublic: &True,
		}
		db.Create(&forkedRepo)
		forkRecord := models.RepositoryFork{
			OriginalRepoID: originalRepo.ID,
			ForkedRepoID:   forkedRepo.ID,
			UserID:         normalUser.ID,
		}
		db.Create(&forkRecord)

		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(originalRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+ownerToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 验证Fork关联已删除
		var deletedFork models.RepositoryFork
		err := db.Where("original_repo_id = ?", originalRepo.ID).First(&deletedFork).Error
		assert.Error(t, err)
		// 验证Fork出来的仓库不受影响
		var existingForkedRepo models.Repository
		err = db.Where("id = ?", forkedRepo.ID).First(&existingForkedRepo).Error
		assert.NoError(t, err)
	})

	// 测试场景7: 管理员角色用户尝试删除仓库（仅所有者可删除）
	t.Run("admin role user try to delete repository", func(t *testing.T) {
		// 创建仓库
		adminTestRepo := models.Repository{
			UserID:   ownerUser.ID,
			Name:     "admin-test-repo",
			IsPublic: &True,
		}
		db.Create(&adminTestRepo)
		ownerMemberAdmin := models.RepositoryMember{
			RepositoryID: adminTestRepo.ID,
			UserID:       ownerUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&ownerMemberAdmin)

		// 添加普通用户为管理员
		adminMember := models.RepositoryMember{
			RepositoryID: adminTestRepo.ID,
			UserID:       normalUser.ID,
			Role:         models.RepoRoleAdmin,
		}
		db.Create(&adminMember)

		// 使用普通用户（管理员角色）尝试删除
		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(adminTestRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+normalToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限删除该仓库", response["msg"])
	})

	// 测试场景8: 删除有多个不同角色成员的仓库，验证所有成员都被删除
	t.Run("delete repository with multiple members of different roles", func(t *testing.T) {
		// 创建仓库
		multiMemberRepo := models.Repository{
			UserID:   ownerUser.ID,
			Name:     "multi-member-repo",
			IsPublic: &True,
		}
		db.Create(&multiMemberRepo)
		// 添加所有者
		ownerMemberMulti := models.RepositoryMember{
			RepositoryID: multiMemberRepo.ID,
			UserID:       ownerUser.ID,
			Role:         models.RepoRoleOwner,
		}
		db.Create(&ownerMemberMulti)
		// 添加管理员
		adminMemberMulti := models.RepositoryMember{
			RepositoryID: multiMemberRepo.ID,
			UserID:       normalUser.ID,
			Role:         models.RepoRoleAdmin,
		}
		db.Create(&adminMemberMulti)
		// 添加开发者
		devUser := models.User{Username: "devuser", Email: "dev@example.com", Status: 1}
		_ = devUser.SetPassword("password123")
		db.Create(&devUser)
		devMember := models.RepositoryMember{
			RepositoryID: multiMemberRepo.ID,
			UserID:       devUser.ID,
			Role:         models.RepoRoleDeveloper,
		}
		db.Create(&devMember)
		// 添加访客
		guestUser := models.User{Username: "guestuser", Email: "guest@example.com", Status: 1}
		_ = guestUser.SetPassword("password123")
		db.Create(&guestUser)
		guestMember := models.RepositoryMember{
			RepositoryID: multiMemberRepo.ID,
			UserID:       guestUser.ID,
			Role:         models.RepoRoleGuest,
		}
		db.Create(&guestMember)

		// 删除仓库
		req, _ := http.NewRequest("DELETE", "/api/repo/"+fmt.Sprint(multiMemberRepo.ID), nil)
		req.Header.Set("Authorization", "Bearer "+ownerToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 验证所有成员已删除
		var memberCount int64
		db.Model(&models.RepositoryMember{}).Where("repository_id = ?", multiMemberRepo.ID).Count(&memberCount)
		assert.Equal(t, int64(0), memberCount)
	})
}

// TestRepositoryController_ToggleStarRepository 测试切换星标仓库接口
func TestRepositoryController_ToggleStarRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "togglestaruser", Email: "togglestar@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 创建另一个测试用户（用于私有仓库测试）
	otherUser := models.User{Username: "toggleother", Email: "toggleother@example.com", Status: 1}
	_ = otherUser.SetPassword("password123")
	db.Create(&otherUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建测试公开仓库
	publicRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "public-toggle-repo",
		IsPublic: &True,
		StarCount: 0,
	}
	db.Create(&publicRepo)

	// 创建测试私有仓库
	privateRepo := models.Repository{
		UserID:   otherUser.ID,
		Name:     "private-toggle-repo",
		IsPublic: &False,
	}
	db.Create(&privateRepo)

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.POST("/:id/toggle-star", controller.ToggleStarRepository)

	// 测试场景1: 第一次调用星标公开仓库成功
	t.Run("first toggle star public repository (star)", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/toggle-star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "星标成功", response["msg"])
		assert.Equal(t, true, response["data"].(map[string]interface{})["is_starred"])
		assert.Equal(t, float64(1), response["data"].(map[string]interface{})["star_count"])

		// 验证星标记录存在
		var star models.RepositoryStar
		err := db.Where("repository_id = ? AND user_id = ?", publicRepo.ID, testUser.ID).First(&star).Error
		assert.NoError(t, err)
		// 验证星标计数正确
		var repo models.Repository
		db.First(&repo, publicRepo.ID)
		assert.Equal(t, 1, repo.StarCount)
	})

	// 测试场景2: 第二次调用同一仓库取消星标成功
	t.Run("second toggle star same repository (unstar)", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/toggle-star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, "取消星标成功", response["msg"])
		assert.Equal(t, false, response["data"].(map[string]interface{})["is_starred"])
		assert.Equal(t, float64(0), response["data"].(map[string]interface{})["star_count"])

		// 验证星标记录已删除
		var star models.RepositoryStar
		err := db.Where("repository_id = ? AND user_id = ?", publicRepo.ID, testUser.ID).First(&star).Error
		assert.Error(t, err)
		// 验证星标计数正确
		var repo models.Repository
		db.First(&repo, publicRepo.ID)
		assert.Equal(t, 0, repo.StarCount)
	})

	// 测试场景3: 切换星标不存在的仓库返回404
	t.Run("toggle star non-existent repository", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/9999/toggle-star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(404), response["code"])
		assert.Equal(t, "仓库不存在", response["msg"])
	})

	// 测试场景4: 无权限切换星标私有仓库返回403
	t.Run("toggle star private repository without permission", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(privateRepo.ID)+"/toggle-star", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(403), response["code"])
		assert.Equal(t, "无权限访问该仓库", response["msg"])
	})

	// 测试场景5: 未授权访问返回401
	t.Run("toggle star repository without token", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/repo/"+fmt.Sprint(publicRepo.ID)+"/toggle-star", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestRepositoryController_GetUserStarredRepositories 测试获取用户星标仓库列表接口
func TestRepositoryController_GetUserStarredRepositories(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupRepositoryTestDB()
	controller := controllers.NewRepositoryController(db)

	// 创建测试用户
	testUser := models.User{Username: "starredlistuser", Email: "starredlist@example.com", Status: 1}
	_ = testUser.SetPassword("password123")
	db.Create(&testUser)

	// 生成有效JWT token
	validToken, _, _ := utils.GenerateToken(testUser.ID, testUser.Username)

	// 创建多个测试公开仓库
	repo1 := models.Repository{
		UserID:   testUser.ID,
		Name:     "starred-repo-1",
		IsPublic: &True,
	}
	db.Create(&repo1)
	repo2 := models.Repository{
		UserID:   testUser.ID,
		Name:     "starred-repo-2",
		IsPublic: &True,
	}
	db.Create(&repo2)
	repo3 := models.Repository{
		UserID:   testUser.ID,
		Name:     "starred-repo-3",
		IsPublic: &True,
	}
	db.Create(&repo3)

	// 给用户添加星标记录
	star1 := models.RepositoryStar{
		RepositoryID: repo1.ID,
		UserID:       testUser.ID,
	}
	db.Create(&star1)
	star2 := models.RepositoryStar{
		RepositoryID: repo2.ID,
		UserID:       testUser.ID,
	}
	db.Create(&star2)
	// repo3不添加星标

	r := gin.Default()
	authGroup := r.Group("/api/repo")
	authGroup.Use(middlewares.JWTAuth())
	authGroup.GET("/starred", controller.GetUserStarredRepositories)

	// 测试场景1: 查询有星标仓库的用户，返回正确列表
	t.Run("get user starred repositories list", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/starred?page=1&page_size=10", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, float64(2), response["data"].(map[string]interface{})["total"])
		assert.Len(t, response["data"].(map[string]interface{})["list"], 2)
	})

	// 测试场景2: 查询无星标仓库的用户，返回空列表
	t.Run("get user starred repositories with no stars", func(t *testing.T) {
		// 创建新用户无星标
		newUser := models.User{Username: "nostaruser", Email: "nostar@example.com", Status: 1}
		_ = newUser.SetPassword("password123")
		db.Create(&newUser)
		newToken, _, _ := utils.GenerateToken(newUser.ID, newUser.Username)

		req, _ := http.NewRequest("GET", "/api/repo/starred", nil)
		req.Header.Set("Authorization", "Bearer "+newToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(200), response["code"])
		assert.Equal(t, float64(0), response["data"].(map[string]interface{})["total"])
		assert.Len(t, response["data"].(map[string]interface{})["list"], 0)
	})

	// 测试场景3: 分页查询正常工作
	t.Run("get user starred repositories with pagination", func(t *testing.T) {
		// 添加更多星标
		star3 := models.RepositoryStar{
			RepositoryID: repo3.ID,
			UserID:       testUser.ID,
		}
		db.Create(&star3)

		// 第一页每页1条
		req, _ := http.NewRequest("GET", "/api/repo/starred?page=1&page_size=1", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, float64(3), response["data"].(map[string]interface{})["total"])
		assert.Len(t, response["data"].(map[string]interface{})["list"], 1)
	})

	// 测试场景4: 未授权访问返回401
	t.Run("get user starred repositories without token", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/repo/starred", nil)
		// 不添加Authorization头
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}



/*
// Test case 4: Create repository with invalid name
func TestRepositoryController_CreateRepository_InvalidName(t *testing.T) {
	r := setupTestRouter()
	user := createTestUser(t)
	token := generateTestToken(user.ID)

	// Test name with special characters
	body := map[string]interface{}{
		"name":        "invalid/name*",
		"description": "test repo",
		"private":     false,
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Test too long name
	longName := strings.Repeat("a", 101)
	body["name"] = longName
	jsonBody, _ = json.Marshal(body)
	req, _ = http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Test case 5: Create private repository with no permission
func TestRepositoryController_CreateRepository_PrivateNoPermission(t *testing.T) {
	r := setupTestRouter()
	// Create regular user with no private repo permission
	user := createTestUserWithLimit(t, 0)
	token := generateTestToken(user.ID)

	body := map[string]interface{}{
		"name":        "private-repo-test",
		"description": "test private repo",
		"private":     true,
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/api/repo/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// Test case 6: Toggle star on private repo no access
func TestRepositoryController_ToggleStarRepository_PrivateNoAccess(t *testing.T) {
	r := setupTestRouter()
	owner := createTestUser(t)
	otherUser := createTestUser(t)
	token := generateTestToken(otherUser.ID)
	repo := createTestRepository(t, owner.ID, "private-repo-star", true)

	req, _ := http.NewRequest("POST", "/api/repo/"+strconv.Itoa(int(repo.ID))+"/toggle-star", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// Test case 7: Unstar repo not logged in
func TestRepositoryController_UnstarRepository_NotLoggedIn(t *testing.T) {
	r := setupTestRouter()
	user := createTestUser(t)
	repo := createTestRepository(t, user.ID, "public-repo", false)
	addTestStar(t, user.ID, repo.ID)

	req, _ := http.NewRequest("POST", "/api/repo/"+strconv.Itoa(int(repo.ID))+"/unstar", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Test case 10: Fork private repo no access
func TestRepositoryController_ForkRepository_PrivateNoAccess(t *testing.T) {
	r := setupTestRouter()
	owner := createTestUser(t)
	otherUser := createTestUser(t)
	token := generateTestToken(otherUser.ID)
	repo := createTestRepository(t, owner.ID, "private-fork-repo", true)

	req, _ := http.NewRequest("POST", "/api/repo/"+strconv.Itoa(int(repo.ID))+"/fork", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// Test case 11: Star archived repository
func TestRepositoryController_StarRepository_Archived(t *testing.T) {
	r := setupTestRouter()
	user := createTestUser(t)
	token := generateTestToken(user.ID)
	repo := createTestRepository(t, user.ID, "archived-repo", false)
	// Mark repo as archived
	repo.Archived = true
	global.DB.Save(&repo)

	req, _ := http.NewRequest("POST", "/api/repo/"+strconv.Itoa(int(repo.ID))+"/star", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Test case 12: Get repository list with invalid page size
func TestRepositoryController_GetRepositoryList_InvalidPageSize(t *testing.T) {
	r := setupTestRouter()
	user := createTestUser(t)
	token := generateTestToken(user.ID)

	// Test negative page size
	req, _ := http.NewRequest("GET", "/api/repo/list?type=personal&page=1&page_size=-10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code) // Should default to valid size

	// Test too large page size
	req, _ = http.NewRequest("GET", "/api/repo/list?type=personal&page=1&page_size=1000", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code) // Should cap to max size
}
*/

