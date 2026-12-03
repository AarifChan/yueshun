package handler

import (
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zhizhang-server/internal/api/middleware"
	"zhizhang-server/internal/model"
)

func setupMallProductDetailDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupTestDB(t)
	if err := db.AutoMigrate(
		&model.ProductCategory{},
		&model.Brand{},
		&model.Product{},
		&model.ProductUnit{},
		&model.ProductSpecItem{},
		&model.ProductBarcode{},
		&model.ProductTagRelation{},
		&model.Warehouse{},
		&model.Stock{},
		&model.PriceLevel{},
		&model.ProductPrice{},
		&model.SalesOutStock{},
		&model.SalesOutStockItem{},
		&model.Promotion{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func setupProductRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	authorized := r.Group("/api/v1")
	authorized.Use(middleware.JWTMiddleware())
	NewProductHandler(db).RegisterRoutes(authorized)
	return r
}

func TestGetProductMallDetailExtras(t *testing.T) {
	db := setupMallProductDetailDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900003333")

	cat := model.ProductCategory{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID}, Name: "钳具", Status: 1}
	if err := db.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	wh := model.Warehouse{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID}, Name: "主仓", Code: "WH01", Status: 1}
	if err := db.Create(&wh).Error; err != nil {
		t.Fatal(err)
	}
	otherWH := model.Warehouse{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID}, Name: "测试仓库A", Code: "WH-T1", Status: 1}
	if err := db.Create(&otherWH).Error; err != nil {
		t.Fatal(err)
	}

	product := model.Product{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CategoryID:           cat.ID,
		Name:                 "电缆剥线钳",
		Code:                 "SP2407000645",
		Specification:        "8寸电缆剥线钳",
		Unit:                 "支",
		PurchasePrice:        8.8,
		RetailPrice:          0,
		Image:                "/uploads/handday/products/cable.png",
		Status:               1,
		WarehouseID:          0,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProductUnit{ProductID: product.ID, Name: "支", Conversion: 1, IsDefault: true, AllowSale: 1, DefaultSale: 1, RefPrice: 8.8, RetailPrice: 11.5, Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProductSpecItem{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		ProductID:            product.ID,
		SpecValue:            "8寸电缆剥线钳",
		Code:                 "SP2407000645",
		OnShelf:              1,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Stock{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		WarehouseID:          wh.ID,
		ProductID:            product.ID,
		Quantity:             17,
	}).Error; err != nil {
		t.Fatal(err)
	}

	level := model.PriceLevel{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID}, Name: "默认级别", IsDefault: true, Status: 1}
	if err := db.Create(&level).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProductPrice{ProductID: product.ID, UnitID: 0, LevelID: level.ID, CustomerID: 0, Price: 9.9, Status: 1}).Error; err != nil {
		t.Fatal(err)
	}

	out := model.SalesOutStock{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		BillNo:               "CK001",
		BillDate:             time.Now(),
		Status:               "completed",
		WarehouseID:          wh.ID,
	}
	if err := db.Create(&out).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.SalesOutStockItem{OutStockID: out.ID, ProductID: product.ID, Quantity: 3}).Error; err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	// 进行中但未点名该商品：不能出现在详情里
	if err := db.Create(&model.Promotion{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Type:                 "seckill",
		Name:                 "全场活动",
		StartAt:              now.Add(-time.Hour),
		EndAt:                now.Add(2 * time.Hour),
		ProductIDs:           "",
		Status:               1,
	}).Error; err != nil {
		t.Fatal(err)
	}
	// 点名了该商品且进行中
	active := model.Promotion{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Type:                 "seckill",
		Name:                 "剥线钳特价",
		StartAt:              now.Add(-time.Hour),
		EndAt:                now.Add(29*24*time.Hour + 2*time.Hour),
		ProductIDs:           "999," + fmt.Sprint(product.ID),
		Status:               1,
	}
	if err := db.Create(&active).Error; err != nil {
		t.Fatal(err)
	}

	r := setupProductRouter(db)
	w := performRequest(r, "GET", "/api/v1/products/"+fmt.Sprint(product.ID), nil, authHeader(t, company.ID, emp.ID))
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("expected 200, got %v body=%s", resp["code"], w.Body.String())
	}
	data := resp["data"].(map[string]interface{})
	if data["warehouseName"] != "主仓" {
		t.Fatalf("warehouseName = %v", data["warehouseName"])
	}
	if data["defaultPrice"].(float64) != 9.9 {
		t.Fatalf("defaultPrice = %v", data["defaultPrice"])
	}
	if data["salesQty"].(float64) != 3 {
		t.Fatalf("salesQty = %v", data["salesQty"])
	}
	if data["totalStock"].(float64) != 17 {
		t.Fatalf("totalStock = %v", data["totalStock"])
	}
	mainImages, _ := data["mainImages"].([]interface{})
	if len(mainImages) != 1 || mainImages[0] != product.Image {
		t.Fatalf("mainImages = %v", data["mainImages"])
	}
	specImages, _ := data["specImages"].([]interface{})
	if specImages == nil || len(specImages) != 0 {
		t.Fatalf("specImages should be empty, got %v", data["specImages"])
	}
	seckill, ok := data["seckill"].(map[string]interface{})
	if !ok {
		t.Fatalf("seckill = %v", data["seckill"])
	}
	if seckill["name"] != "剥线钳特价" {
		t.Fatalf("seckill name = %v", seckill["name"])
	}
	specs, _ := data["specs"].([]interface{})
	if len(specs) != 1 {
		t.Fatalf("specs = %v", data["specs"])
	}
	spec := specs[0].(map[string]interface{})
	if spec["specValue"] != "8寸电缆剥线钳" {
		t.Fatalf("specValue = %v", spec["specValue"])
	}
	if spec["stock"].(float64) != 17 || spec["price"].(float64) != 8.8 {
		t.Fatalf("spec stock/price = %v (want purchase 8.8, not default/retail)", spec)
	}
	warehouses, _ := data["warehouses"].([]interface{})
	if len(warehouses) != 1 {
		t.Fatalf("warehouses should only include 主仓 (has stock), got %v", data["warehouses"])
	}
	if warehouses[0].(map[string]interface{})["name"] != "主仓" {
		t.Fatalf("warehouse = %v", warehouses[0])
	}

	other := model.Product{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CategoryID:           cat.ID,
		Name:                 "其他商品",
		Code:                 "OTHER",
		Unit:                 "个",
		Status:               1,
	}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	w2 := performRequest(r, "GET", "/api/v1/products/"+fmt.Sprint(other.ID), nil, authHeader(t, company.ID, emp.ID))
	data2 := parseBody(t, w2)["data"].(map[string]interface{})
	if data2["seckill"] != nil {
		t.Fatalf("unlisted product must not get seckill, got %v", data2["seckill"])
	}
	if data2["warehouseName"] != "" {
		t.Fatalf("no warehouse data should leave warehouseName empty, got %v", data2["warehouseName"])
	}
	main2, _ := data2["mainImages"].([]interface{})
	if main2 == nil {
		main2 = []interface{}{}
	}
	if len(main2) != 0 {
		t.Fatalf("mainImages should be empty, got %v", data2["mainImages"])
	}
}

func TestPromotionIncludesProduct(t *testing.T) {
	if promotionIncludesProduct("", 12) {
		t.Fatal("empty list must not include any product")
	}
	if promotionIncludesProduct("1,2,3", 12) {
		t.Fatal("unlisted id")
	}
	if !promotionIncludesProduct("12", 12) {
		t.Fatal("exact id")
	}
	if !promotionIncludesProduct(" 9, 12 ,15", 12) {
		t.Fatal("trimmed list should match")
	}
}
