package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zhizhang-server/internal/api/middleware"
	"zhizhang-server/internal/model"
	"zhizhang-server/internal/pkg/response"
)

// resolveMallCompanyID 已登录用 JWT 中的公司；未登录时若库中只有一家公司则用它，
// 多家时优先 code=DEFAULT，否则取 id 最小的一家。不会在未登录时 401。
func resolveMallCompanyID(db *gorm.DB, c *gin.Context) uint {
	if id := middleware.GetCompanyID(c); id > 0 {
		return id
	}
	middleware.TryOptionalAuth(c)
	if id := middleware.GetCompanyID(c); id > 0 {
		return id
	}
	var count int64
	db.Model(&model.Company{}).Count(&count)
	var company model.Company
	if count == 1 {
		if err := db.Order("id ASC").First(&company).Error; err == nil {
			return company.ID
		}
		return 0
	}
	if err := db.Where("code = ?", "DEFAULT").First(&company).Error; err == nil {
		return company.ID
	}
	if err := db.Order("id ASC").First(&company).Error; err == nil {
		return company.ID
	}
	return 0
}

// GetMallCategoryTree 商城分类树只读接口，未登录可访问。
// 仅返回「显示到小程序商城」的分类（status=1），不返回商品列表、价格或库存。
func (h *ProductHandler) GetMallCategoryTree(c *gin.Context) {
	companyID := resolveMallCompanyID(h.db, c)
	if companyID == 0 {
		response.Ok(c, []CategoryTreeNode{})
		return
	}

	var list []model.ProductCategory
	h.db.Where("company_id = ? AND status = ?", companyID, 1).
		Order("sort ASC, created_at DESC").
		Find(&list)

	// 不查询商品表，避免未登录接口泄露商品数量
	tree := buildCategoryTree(list, 0, map[uint]int64{})
	response.Ok(c, tree)
}
