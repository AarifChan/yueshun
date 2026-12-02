package handler

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zhizhang-server/internal/api/middleware"
	"zhizhang-server/internal/model"
)

func setupPublicMallCategoryRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	v1 := r.Group("/api/v1")
	h := NewProductHandler(db)
	v1.GET("/mall/categories/tree", h.GetMallCategoryTree)
	authorized := v1.Group("")
	authorized.Use(middleware.JWTMiddleware())
	h.RegisterRoutes(authorized)
	return r
}

func TestGetMallCategoryTreeUnauthorizedOK(t *testing.T) {
	db := setupTestDB(t)
	if err := db.AutoMigrate(&model.ProductCategory{}, &model.Product{}); err != nil {
		t.Fatal(err)
	}
	company, _, _, _ := seedTenant(t, db)
	visible := model.ProductCategory{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "五金工具类",
		Status:               1,
		Sort:                 1,
	}
	hidden := model.ProductCategory{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "隐藏分类",
		Status:               0,
		Sort:                 2,
	}
	if err := db.Create(&visible).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&hidden).Error; err != nil {
		t.Fatal(err)
	}
	// GORM 在 Status=0 时会套用 default:1，需显式更新为下架
	if err := db.Model(&hidden).Update("status", 0).Error; err != nil {
		t.Fatal(err)
	}
	child := model.ProductCategory{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		ParentID:             visible.ID,
		Name:                 "工具类",
		Status:               1,
		Sort:                 1,
	}
	if err := db.Create(&child).Error; err != nil {
		t.Fatal(err)
	}

	r := setupPublicMallCategoryRouter(db)

	w := performRequest(r, "GET", "/api/v1/mall/categories/tree", nil, nil)
	if w.Code != 200 {
		t.Fatalf("public tree expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Code int                `json:"code"`
		Data []CategoryTreeNode `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != 200 {
		t.Fatalf("biz code=%d body=%s", body.Code, w.Body.String())
	}
	if len(body.Data) != 1 || body.Data[0].Name != "五金工具类" {
		t.Fatalf("expected only visible root, got %+v", body.Data)
	}
	if len(body.Data[0].Children) != 1 || body.Data[0].Children[0].Name != "工具类" {
		t.Fatalf("expected child 工具类, got %+v", body.Data[0].Children)
	}

	w = performRequest(r, "GET", "/api/v1/products?mall=1&status=1&page=1&pageSize=1", nil, nil)
	if w.Code != 401 {
		t.Fatalf("product list must stay 401 when logged out, got %d body=%s", w.Code, w.Body.String())
	}
	w = performRequest(r, "GET", "/api/v1/products/categories/tree?mall=1", nil, nil)
	if w.Code != 401 {
		t.Fatalf("admin category tree must stay 401 when logged out, got %d body=%s", w.Code, w.Body.String())
	}
}
