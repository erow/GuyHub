package controllers

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/guyhub/guyhub-backend/models"
)

// RepositoryController 仓库控制器
type RepositoryController struct {
	DB *gorm.DB
}

// NewRepositoryController 创建仓库控制器实例
func NewRepositoryController(db *gorm.DB) *RepositoryController {
	return &RepositoryController{DB: db}
}

// CreateRepositoryRequest 创建仓库请求体
type CreateRepositoryRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=1000"`
	IsPublic    *bool   `json:"is_public"`
}

// CreateRepository 创建仓库接口
func (rc *RepositoryController) CreateRepository(c *gin.Context) {
	var req CreateRepositoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	// Set default value for IsPublic if not provided
	if req.IsPublic == nil {
		isPublic := true
		req.IsPublic = &isPublic
	}

	userID := c.GetUint("user_id")

	// 检查用户下是否已有同名仓库
	var existingRepo models.Repository
	if err := rc.DB.Where("user_id = ? AND name = ?", userID, req.Name).First(&existingRepo).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "你已存在同名仓库",
		})
		return
	}

	// 创建仓库
	repo := models.Repository{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		IsPublic:    req.IsPublic,
	}

	tx := rc.DB.Begin()
	if err := tx.Create(&repo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "创建仓库失败: " + err.Error(),
		})
		return
	}

	// 添加创建者为所有者
	member := models.RepositoryMember{
		RepositoryID: repo.ID,
		UserID:       userID,
		Role:         models.RepoRoleOwner,
	}
	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "添加仓库所有者失败: " + err.Error(),
		})
		return
	}

	tx.Commit()

	// 返回仓库信息
	rc.DB.Preload("User").First(&repo, repo.ID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "创建仓库成功",
		"data": repo,
	})
}

// GetRepositoryListRequest 查询仓库列表请求
type GetRepositoryListRequest struct {
	Page     int    `form:"page" default:"1"`
	PageSize int    `form:"page_size" default:"10"`
	Type     string `form:"type" binding:"oneof=personal public" default:"personal"` // personal: 个人仓库, public: 公开仓库
}

// UpdateRepositoryRequest 修改仓库请求
type UpdateRepositoryRequest struct {
	Name        string `json:"name" binding:"min=1,max=100"`
	Description string `json:"description" binding:"max=1000"`
	IsPublic    *bool  `json:"is_public"` // 使用指针避免false无法识别
}

// GetRepositoryList 查询仓库列表
func (rc *RepositoryController) GetRepositoryList(c *gin.Context) {
	var req GetRepositoryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	userID := c.GetUint("user_id")
	offset := (req.Page - 1) * req.PageSize

	// 先构建基础查询条件用于计数
	baseQuery := rc.DB.Model(&models.Repository{})
	if req.Type == "personal" {
		// 查询个人所有仓库（包括私有）
		baseQuery = baseQuery.Where("user_id = ?", userID)
	} else {
		// 查询公开仓库
		baseQuery = baseQuery.Where("is_public = ?", true)
	}

	// 查询总数
	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "查询总数失败: " + err.Error(),
		})
		return
	}

	// 构建查询列表的query
	var repos []models.Repository
	listQuery := baseQuery.Preload("User").Offset(offset).Limit(req.PageSize).Order("created_at desc")
	if err := listQuery.Find(&repos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "查询仓库列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"data": gin.H{
			"list":      repos,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// GetRepositoryDetail 查询仓库详情
func (rc *RepositoryController) GetRepositoryDetail(c *gin.Context) {
	repoID := c.Param("id")
	var repo models.Repository
	if err := rc.DB.Preload("User").First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	userID := c.GetUint("user_id")
	// 私有仓库校验访问权限
	if !*repo.IsPublic {
		var member models.RepositoryMember
		if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权限访问该仓库",
			})
			return
		}
	}

	// 查询仓库成员列表
	var members []models.RepositoryMember
	rc.DB.Preload("User").Where("repository_id = ?", repo.ID).Find(&members)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"data": gin.H{
			"repository": repo,
			"members":    members,
		},
	})
}

// UpdateRepository 修改仓库信息
func (rc *RepositoryController) UpdateRepository(c *gin.Context) {
	repoID := c.Param("id")
	var req UpdateRepositoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}

	userID := c.GetUint("user_id")
	var repo models.Repository
	if err := rc.DB.First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	// 校验权限：仅所有者/管理员可操作
	var member models.RepositoryMember
	if err := rc.DB.Where("repository_id = ? AND user_id = ? AND role IN (?, ?)", repo.ID, userID, models.RepoRoleOwner, models.RepoRoleAdmin).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 403,
			"msg":  "无权限修改该仓库",
		})
		return
	}

	// 检查是否有同名仓库
	if req.Name != "" && req.Name != repo.Name {
		var existingRepo models.Repository
		if err := rc.DB.Where("user_id = ? AND name = ? AND id != ?", repo.UserID, req.Name, repo.ID).First(&existingRepo).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "已存在同名仓库",
			})
			return
		}
		repo.Name = req.Name
	}

	// 更新字段
	if req.Description != "" {
		repo.Description = req.Description
	}
	if req.IsPublic != nil {
		repo.IsPublic = req.IsPublic
	}

	if err := rc.DB.Save(&repo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新仓库失败: " + err.Error(),
		})
		return
	}

	// 重新加载关联用户信息
	rc.DB.Preload("User").First(&repo, repo.ID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "更新成功",
		"data": repo,
	})
}

// DeleteRepository 删除仓库
func (rc *RepositoryController) DeleteRepository(c *gin.Context) {
	repoID := c.Param("id")
	userID := c.GetUint("user_id")

	var repo models.Repository
	if err := rc.DB.First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	// 校验权限：仅所有者可删除
	var member models.RepositoryMember
	if err := rc.DB.Where("repository_id = ? AND user_id = ? AND role = ?", repo.ID, userID, models.RepoRoleOwner).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 403,
			"msg":  "无权限删除该仓库",
		})
		return
	}

	// 开启事务删除相关数据
	tx := rc.DB.Begin()

	// 删除仓库成员
	if err := tx.Where("repository_id = ?", repo.ID).Delete(&models.RepositoryMember{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除仓库成员失败: " + err.Error(),
		})
		return
	}

	// 删除仓库星标
	if err := tx.Where("repository_id = ?", repo.ID).Delete(&models.RepositoryStar{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除仓库星标失败: " + err.Error(),
		})
		return
	}

	// 删除Fork关联
	if err := tx.Where("original_repo_id = ? OR forked_repo_id = ?", repo.ID, repo.ID).Delete(&models.RepositoryFork{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除Fork关联失败: " + err.Error(),
		})
		return
	}

	// 删除仓库本身
	if err := tx.Delete(&repo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除仓库失败: " + err.Error(),
		})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除仓库成功",
	})
}

// ToggleStarRepository 星标/取消星标仓库
func (rc *RepositoryController) ToggleStarRepository(c *gin.Context) {
	repoID := c.Param("id")
	userID := c.GetUint("user_id")

	// 检查仓库是否存在
	var repo models.Repository
	if err := rc.DB.First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	// 私有仓库校验访问权限
	if !*repo.IsPublic {
		var member models.RepositoryMember
		if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权限访问该仓库",
			})
			return
		}
	}

	// 检查是否已经星标
	var star models.RepositoryStar
	err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&star).Error

	tx := rc.DB.Begin()
	if err == nil {
		// 已星标，取消星标
		if err := tx.Delete(&star).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "取消星标失败: " + err.Error(),
			})
			return
		}
		// 星标数减1
		repo.StarCount -= 1
		if err := tx.Save(&repo).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "更新星标数量失败: " + err.Error(),
			})
			return
		}
		tx.Commit()
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "取消星标成功",
			"data": gin.H{"is_starred": false, "star_count": repo.StarCount},
		})
	} else {
		// 未星标，添加星标
		newStar := models.RepositoryStar{
			RepositoryID: repo.ID,
			UserID:       userID,
		}
		if err := tx.Create(&newStar).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "星标失败: " + err.Error(),
			})
			return
		}
		// 星标数加1
		repo.StarCount += 1
		if err := tx.Save(&repo).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "更新星标数量失败: " + err.Error(),
			})
			return
		}
		tx.Commit()
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "星标成功",
			"data": gin.H{"is_starred": true, "star_count": repo.StarCount},
		})
	}
}

// GetUserStarredRepositories 查询用户星标仓库列表
func (rc *RepositoryController) GetUserStarredRepositories(c *gin.Context) {
	userID := c.GetUint("user_id")
	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	pageSizeStr := c.DefaultQuery("page_size", "10")
	pageSize, _ := strconv.Atoi(pageSizeStr)
	offset := (page - 1) * pageSize

	var stars []models.RepositoryStar
	var total int64

	// 查询星标记录
	query := rc.DB.Model(&models.RepositoryStar{}).Where("user_id = ?", userID)
	query.Count(&total)
	if err := query.Offset(offset).Limit(pageSize).Order("created_at desc").Find(&stars).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "查询星标列表失败: " + err.Error(),
		})
		return
	}

	// 提取仓库ID
	repoIDs := make([]uint, len(stars))
	for i, star := range stars {
		repoIDs[i] = star.RepositoryID
	}

	// 查询仓库详情
	var repos = []models.Repository{}
	if len(repoIDs) > 0 {
		if err := rc.DB.Preload("User").Where("id IN ?", repoIDs).Order("created_at desc").Find(&repos).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "查询仓库详情失败: " + err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"data": gin.H{
			"list":      repos,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// ForkRepository Fork仓库
func (rc *RepositoryController) ForkRepository(c *gin.Context) {
	repoID := c.Param("id")
	userID := c.GetUint("user_id")

	// 检查原仓库是否存在
	var originalRepo models.Repository
	if err := rc.DB.First(&originalRepo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "原始仓库不存在",
		})
		return
	}

	// 检查原仓库是否公开
	if !*originalRepo.IsPublic {
		var member models.RepositoryMember
		if err := rc.DB.Where("repository_id = ? AND user_id = ?", originalRepo.ID, userID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权限访问该仓库",
			})
			return
		}
	}

	// 检查是否已经Fork过该仓库
	var existingFork models.RepositoryFork
	if err := rc.DB.Where("original_repo_id = ? AND user_id = ?", originalRepo.ID, userID).First(&existingFork).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "你已经Fork过该仓库",
		})
		return
	}

	// 检查用户下是否已有同名仓库
	var existingRepo models.Repository
	if err := rc.DB.Where("user_id = ? AND name = ?", userID, originalRepo.Name).First(&existingRepo).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "你已存在同名仓库，请先重命名或删除",
		})
		return
	}

	tx := rc.DB.Begin()

	// 创建Fork后的新仓库
	newRepo := models.Repository{
		UserID:      userID,
		Name:        originalRepo.Name,
		Description: originalRepo.Description,
		IsPublic:    originalRepo.IsPublic,
	}
	if err := tx.Create(&newRepo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "创建Fork仓库失败: " + err.Error(),
		})
		return
	}

	// 添加创建者为所有者
	member := models.RepositoryMember{
		RepositoryID: newRepo.ID,
		UserID:       userID,
		Role:         models.RepoRoleOwner,
	}
	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "添加仓库所有者失败: " + err.Error(),
		})
		return
	}

	// 创建Fork关联记录
	forkRecord := models.RepositoryFork{
		OriginalRepoID: originalRepo.ID,
		ForkedRepoID:   newRepo.ID,
		UserID:         userID,
	}
	if err := tx.Create(&forkRecord).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "创建Fork关联失败: " + err.Error(),
		})
		return
	}

	// 原仓库Fork数加1
	originalRepo.ForkCount += 1
	if err := tx.Save(&originalRepo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新Fork数量失败: " + err.Error(),
		})
		return
	}

	tx.Commit()

	// 加载新仓库关联用户信息
	rc.DB.Preload("User").First(&newRepo, newRepo.ID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "Fork成功",
		"data": newRepo,
	})
}

// StarRepository 星标仓库接口
func (rc *RepositoryController) StarRepository(c *gin.Context) {
	repoID := c.Param("id")
	userID := c.GetUint("user_id")

	// 检查仓库是否存在
	var repo models.Repository
	if err := rc.DB.First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	// 私有仓库校验访问权限
	if !*repo.IsPublic {
		var member models.RepositoryMember
		if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权限访问该仓库",
			})
			return
		}
	}

	// 检查是否已经星标
	var existingStar models.RepositoryStar
	if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&existingStar).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "你已经星标过该仓库",
		})
		return
	}

	// 创建星标
	star := models.RepositoryStar{
		RepositoryID: repo.ID,
		UserID:       userID,
	}
	tx := rc.DB.Begin()
	if err := tx.Create(&star).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "星标失败: " + err.Error(),
		})
		return
	}

	// 星标数加1
	repo.StarCount += 1
	if err := tx.Save(&repo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新星标数量失败: " + err.Error(),
		})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "星标成功",
	})
}

// UnstarRepository 取消星标仓库接口
func (rc *RepositoryController) UnstarRepository(c *gin.Context) {
	repoID := c.Param("id")
	userID := c.GetUint("user_id")

	// 检查仓库是否存在
	var repo models.Repository
	if err := rc.DB.First(&repo, repoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "仓库不存在",
		})
		return
	}

	// 私有仓库校验访问权限
	if !*repo.IsPublic {
		var member models.RepositoryMember
		if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权限访问该仓库",
			})
			return
		}
	}

	// 检查是否已经星标
	var existingStar models.RepositoryStar
	if err := rc.DB.Where("repository_id = ? AND user_id = ?", repo.ID, userID).First(&existingStar).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "你还未星标该仓库",
		})
		return
	}

	// 删除星标
	tx := rc.DB.Begin()
	if err := tx.Delete(&existingStar).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "取消星标失败: " + err.Error(),
		})
		return
	}

	// 星标数减1
	repo.StarCount -= 1
	if err := tx.Save(&repo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新星标数量失败: " + err.Error(),
		})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "取消星标成功",
	})
}