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

func setupMallMeDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupTestDB(t)
	if err := db.AutoMigrate(
		&model.Customer{},
		&model.CompanySetting{},
		&model.InitialBalance{},
		&model.SalesOrder{},
		&model.SalesOutStock{},
		&model.SalesReceipt{},
		&model.SalesReturn{},
		&model.MallOrder{},
		&model.MallAddress{},
		&model.MallInvoice{},
		&model.MallFavorite{},
		&model.Product{},
		&model.Coupon{},
		&model.CouponGrant{},
		&model.PointFlow{},
		&model.PointExchange{},
		&model.MallUserSetting{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func setupMallMeRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	authorized := r.Group("/api/v1")
	authorized.Use(middleware.JWTMiddleware())
	NewMallHandler(db).RegisterRoutes(authorized)
	return r
}

func TestGetMallMeUnauthorized(t *testing.T) {
	db := setupMallMeDB(t)
	r := setupMallMeRouter(db)
	w := performRequest(r, "GET", "/api/v1/mall/me", nil, nil)
	if w.Code != 401 {
		t.Fatalf("expected 401, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGetMallMeWithoutCustomerUsesEmployeeProfile(t *testing.T) {
	db := setupMallMeDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900001111")
	emp.Name = "本地管理员"
	if err := db.Save(&emp).Error; err != nil {
		t.Fatal(err)
	}

	r := setupMallMeRouter(db)
	w := performRequest(r, "GET", "/api/v1/mall/me", nil, authHeader(t, company.ID, emp.ID))
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("expected 200, got %v", resp)
	}
	data := resp["data"].(map[string]interface{})
	if data["name"] != "本地管理员" {
		t.Fatalf("name = %v", data["name"])
	}
	if data["accountName"] != "测试公司-13900001111" {
		t.Fatalf("accountName = %v", data["accountName"])
	}
	if data["customerId"].(float64) != 0 {
		t.Fatalf("customerId should be 0, got %v", data["customerId"])
	}
	if data["payable"].(float64) != 0 || data["creditLimit"].(float64) != 0 || data["prepaid"].(float64) != 0 {
		t.Fatalf("assets should be zero, got %v", data)
	}
}

func TestGetMallMeWithBoundCustomerReturnsLiveBalances(t *testing.T) {
	db := setupMallMeDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900002222")
	emp.Name = "订货员甲"
	if err := db.Save(&emp).Error; err != nil {
		t.Fatal(err)
	}

	customer := model.Customer{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "本地测试客户",
		Code:                 "C-ME-1",
		Phone:                "13900002222",
		CreditLimit:          1500,
		Status:               1,
	}
	if err := db.Create(&customer).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.InitialBalance{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		BizType:              "customer",
		TargetID:             customer.ID,
		Receivable:           100,
		Advance:              50,
	}).Error; err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	if err := db.Create(&model.SalesOutStock{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		WarehouseID:          1,
		BillNo:               "OUT-1",
		BillDate:             day,
		TotalAmount:          200,
		Status:               "completed",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.SalesReceipt{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		AccountID:            1,
		BillNo:               "RC-1",
		BillDate:             day,
		TotalAmount:          80,
		Status:               "completed",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.PointFlow{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		Change:               30,
		Type:                 "grant",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.PointFlow{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		Change:               -5,
		Type:                 "deduct",
	}).Error; err != nil {
		t.Fatal(err)
	}
	coupon := model.Coupon{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "满100减10",
		FaceValue:            10,
		MinAmount:            100,
		Status:               1,
	}
	if err := db.Create(&coupon).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.CouponGrant{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CouponID:             coupon.ID,
		CustomerID:           customer.ID,
		Status:               "unused",
		ReceivedAt:           time.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.CouponGrant{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CouponID:             coupon.ID,
		CustomerID:           customer.ID,
		Status:               "used",
		ReceivedAt:           time.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.MallOrder{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		OrderNo:              "MO-PAY",
		OrderDate:            day,
		TotalAmount:          10,
		Status:               "pending",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.MallOrder{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		OrderNo:              "MO-SHIP",
		OrderDate:            day,
		TotalAmount:          20,
		Status:               "paid",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.MallOrder{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		OrderNo:              "MO-RECV",
		OrderDate:            day,
		TotalAmount:          30,
		Status:               "shipped",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.SalesOrder{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		WarehouseID:          1,
		OrderNo:              "SO-DRAFT",
		OrderDate:            day,
		TotalAmount:          0,
		PaidAmount:           0,
		Status:               "draft",
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.SalesReturn{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		WarehouseID:          1,
		BillNo:               "SR-1",
		BillDate:             day,
		TotalAmount:          15,
		Status:               "pending",
	}).Error; err != nil {
		t.Fatal(err)
	}

	r := setupMallMeRouter(db)
	w := performRequest(r, "GET", "/api/v1/mall/me", nil, authHeader(t, company.ID, emp.ID))
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("expected 200, got %v", resp)
	}
	data := resp["data"].(map[string]interface{})
	if data["name"] != "订货员甲" {
		t.Fatalf("name = %v", data["name"])
	}
	if data["accountName"] != "本地测试客户-13900002222" {
		t.Fatalf("accountName = %v", data["accountName"])
	}
	if data["customerId"].(float64) != float64(customer.ID) {
		t.Fatalf("customerId = %v", data["customerId"])
	}
	// 期初应收100 + 出库200 - 收款80 - 预收50 = 170
	if data["payable"].(float64) != 170 {
		t.Fatalf("payable = %v, want 170", data["payable"])
	}
	if data["prepaid"].(float64) != 50 {
		t.Fatalf("prepaid = %v", data["prepaid"])
	}
	if data["creditLimit"].(float64) != 1500 {
		t.Fatalf("creditLimit = %v", data["creditLimit"])
	}
	if data["points"].(float64) != 25 {
		t.Fatalf("points = %v", data["points"])
	}
	if data["couponCount"].(float64) != 1 {
		t.Fatalf("couponCount = %v", data["couponCount"])
	}
	counts := data["orderCounts"].(map[string]interface{})
	if counts["pendingPay"].(float64) != 1 {
		t.Fatalf("pendingPay = %v", counts["pendingPay"])
	}
	if counts["pendingAudit"].(float64) != 1 {
		t.Fatalf("pendingAudit = %v", counts["pendingAudit"])
	}
	if counts["pendingShip"].(float64) != 1 {
		t.Fatalf("pendingShip = %v", counts["pendingShip"])
	}
	if counts["pendingReceive"].(float64) != 1 {
		t.Fatalf("pendingReceive = %v", counts["pendingReceive"])
	}
	if counts["returns"].(float64) != 1 {
		t.Fatalf("returns = %v", counts["returns"])
	}
}

func TestMallAddressCRUDAndCouponClaim(t *testing.T) {
	db := setupMallMeDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900003333")
	customer := model.Customer{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "地址客户",
		Phone:                "13900003333",
		Status:               1,
	}
	if err := db.Create(&customer).Error; err != nil {
		t.Fatal(err)
	}
	coupon := model.Coupon{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "新人券",
		FaceValue:            5,
		Status:               1,
	}
	if err := db.Create(&coupon).Error; err != nil {
		t.Fatal(err)
	}
	headers := authHeader(t, company.ID, emp.ID)
	r := setupMallMeRouter(db)

	w := performRequest(r, "POST", "/api/v1/mall/addresses", map[string]interface{}{
		"name": "仓库收货", "phone": "13900003333", "region": "广东 深圳", "address": "测试路1号", "isDefault": 1,
	}, headers)
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("create address failed: %v", resp)
	}

	w = performRequest(r, "GET", "/api/v1/mall/addresses", nil, headers)
	resp = parseBody(t, w)
	list, _ := resp["data"].([]interface{})
	if len(list) != 1 {
		t.Fatalf("address list = %v", resp)
	}

	claimURL := fmt.Sprintf("/api/v1/mall/coupons/%d/claim", coupon.ID)
	w = performRequest(r, "POST", claimURL, nil, headers)
	resp = parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("claim coupon failed: %v", resp)
	}
	w = performRequest(r, "POST", claimURL, nil, headers)
	resp = parseBody(t, w)
	if resp["code"].(float64) == 200 {
		t.Fatalf("duplicate claim should fail, got %v", resp)
	}

	w = performRequest(r, "GET", "/api/v1/mall/me", nil, headers)
	resp = parseBody(t, w)
	data := resp["data"].(map[string]interface{})
	if data["couponCount"].(float64) != 1 {
		t.Fatalf("couponCount after claim = %v", data["couponCount"])
	}

	product := model.Product{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "测试商品",
		Code:                 "P-1",
		Unit:                 "个",
		Status:               1,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	w = performRequest(r, "POST", "/api/v1/mall/favorites", map[string]interface{}{"productId": product.ID}, headers)
	if parseBody(t, w)["code"].(float64) != 200 {
		t.Fatalf("add favorite failed: %s", w.Body.String())
	}
	w = performRequest(r, "GET", "/api/v1/mall/favorites", nil, headers)
	favs, _ := parseBody(t, w)["data"].([]interface{})
	if len(favs) != 1 {
		t.Fatalf("favorites = %v", parseBody(t, performRequest(r, "GET", "/api/v1/mall/favorites", nil, headers)))
	}

	w = performRequest(r, "POST", "/api/v1/mall/invoices", map[string]interface{}{
		"titleType": "company", "title": "地址客户", "taxNo": "91440300TEST", "isDefault": 1,
	}, headers)
	if parseBody(t, w)["code"].(float64) != 200 {
		t.Fatalf("create invoice failed: %s", w.Body.String())
	}
}

func TestListMallMeOrdersFiltersByTab(t *testing.T) {
	db := setupMallMeDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900004444")
	customer := model.Customer{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		Name:                 "订单客户",
		Phone:                "13900004444",
		Status:               1,
	}
	if err := db.Create(&customer).Error; err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)
	if err := db.Create(&model.MallOrder{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
		CustomerID:           customer.ID,
		OrderNo:              "MO-1",
		OrderDate:            day,
		TotalAmount:          11,
		Status:               "pending",
	}).Error; err != nil {
		t.Fatal(err)
	}
	r := setupMallMeRouter(db)
	headers := authHeader(t, company.ID, emp.ID)
	w := performRequest(r, "GET", "/api/v1/mall/orders?tab=pendingPay", nil, headers)
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("list orders failed: %v", resp)
	}
	data := resp["data"].(map[string]interface{})
	if data["total"].(float64) != 1 {
		t.Fatalf("pendingPay total = %v, data=%v", data["total"], resp)
	}

	w = performRequest(r, "GET", "/api/v1/mall/orders?tab=returns", nil, headers)
	data = parseBody(t, w)["data"].(map[string]interface{})
	if data["total"].(float64) != 0 {
		t.Fatalf("returns should be empty, got %v", data)
	}

}

func TestPutMallMeSettingsPersistsFontSize(t *testing.T) {
	db := setupMallMeDB(t)
	company, dept, superRole, _ := seedTenant(t, db)
	emp := seedStaff(t, db, company.ID, dept.ID, superRole.ID, "13900005555")
	r := setupMallMeRouter(db)
	headers := authHeader(t, company.ID, emp.ID)

	w := performRequest(r, "GET", "/api/v1/mall/me", nil, headers)
	data := parseBody(t, w)["data"].(map[string]interface{})
	if data["fontSize"] != "normal" {
		t.Fatalf("default fontSize = %v", data["fontSize"])
	}

	w = performRequest(r, "PUT", "/api/v1/mall/me/settings", map[string]string{"fontSize": "large"}, headers)
	resp := parseBody(t, w)
	if resp["code"].(float64) != 200 {
		t.Fatalf("put settings failed: %v", resp)
	}

	w = performRequest(r, "GET", "/api/v1/mall/me", nil, headers)
	data = parseBody(t, w)["data"].(map[string]interface{})
	if data["fontSize"] != "large" {
		t.Fatalf("fontSize after save = %v", data["fontSize"])
	}
}
