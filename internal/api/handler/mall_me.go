package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zhizhang-server/internal/api/middleware"
	"zhizhang-server/internal/model"
	"zhizhang-server/internal/pkg/response"
)

func (h *MallHandler) registerMallMeRoutes(r *gin.RouterGroup) {
	mall := r.Group("/mall")
	{
		mall.GET("/me", h.GetMallMe)
		mall.PUT("/me/settings", h.PutMallMeSettings)
		mall.GET("/orders", h.ListMallMeOrders)
		mall.GET("/statement", h.GetMallStatement)
		mall.GET("/downloads", h.ListMallDownloads)
		mall.GET("/coupons", h.ListMallCoupons)
		mall.POST("/coupons/:id/claim", h.ClaimMallCoupon)
		mall.GET("/point-exchanges", h.ListMallPointExchanges)
		mall.GET("/addresses", h.ListMallAddresses)
		mall.POST("/addresses", h.CreateMallAddress)
		mall.PUT("/addresses/:id", h.UpdateMallAddress)
		mall.DELETE("/addresses/:id", h.DeleteMallAddress)
		mall.GET("/invoices", h.ListMallInvoices)
		mall.POST("/invoices", h.CreateMallInvoice)
		mall.PUT("/invoices/:id", h.UpdateMallInvoice)
		mall.DELETE("/invoices/:id", h.DeleteMallInvoice)
		mall.GET("/favorites", h.ListMallFavorites)
		mall.POST("/favorites", h.AddMallFavorite)
		mall.DELETE("/favorites/:id", h.DeleteMallFavorite)
	}
}

type mallIdentity struct {
	Employee model.Employee
	Company  model.Company
	Customer *model.Customer
}

func (h *MallHandler) loadMallIdentity(c *gin.Context) (*mallIdentity, bool) {
	userID := middleware.GetUserID(c)
	companyID := middleware.GetCompanyID(c)
	if userID == 0 || companyID == 0 {
		response.Unauthorized(c, "未登录")
		return nil, false
	}

	var emp model.Employee
	if err := h.db.First(&emp, userID).Error; err != nil {
		response.NotFound(c, "用户不存在")
		return nil, false
	}

	var company model.Company
	if err := h.db.First(&company, companyID).Error; err != nil {
		response.NotFound(c, "企业不存在")
		return nil, false
	}

	ident := &mallIdentity{Employee: emp, Company: company}
	var customer model.Customer
	q := h.db.Where("company_id = ?", companyID)
	if emp.Phone != "" {
		if err := q.Where("phone = ?", emp.Phone).First(&customer).Error; err == nil {
			ident.Customer = &customer
			return ident, true
		}
	}
	if emp.Name != "" {
		if err := h.db.Where("company_id = ? AND contact = ?", companyID, emp.Name).First(&customer).Error; err == nil {
			ident.Customer = &customer
			return ident, true
		}
	}
	return ident, true
}

func (id *mallIdentity) customerID() uint {
	if id.Customer != nil {
		return id.Customer.ID
	}
	return 0
}

func (id *mallIdentity) accountName() string {
	org := id.Company.Name
	phone := id.Employee.Phone
	if id.Customer != nil {
		if id.Customer.Name != "" {
			org = id.Customer.Name
		}
		if id.Customer.Phone != "" {
			phone = id.Customer.Phone
		}
	}
	org = strings.TrimSpace(org)
	phone = strings.TrimSpace(phone)
	if org != "" && phone != "" {
		return org + "-" + phone
	}
	if org != "" {
		return org
	}
	return phone
}

func (h *MallHandler) mallScope(ident *mallIdentity) *gorm.DB {
	q := h.db.Where("company_id = ? AND operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID)
	if ident.customerID() > 0 {
		q = h.db.Where("company_id = ? AND (customer_id = ? OR (customer_id = 0 AND operator_id = ?))",
			ident.Employee.CompanyID, ident.customerID(), ident.Employee.ID)
	}
	return q
}

type mallOrderCounts struct {
	PendingPay     int64 `json:"pendingPay"`
	PendingAudit   int64 `json:"pendingAudit"`
	PendingShip    int64 `json:"pendingShip"`
	PendingReceive int64 `json:"pendingReceive"`
	Returns        int64 `json:"returns"`
}

func (h *MallHandler) computeMallAssets(ident *mallIdentity) (payable, prepaid, credit float64, points, coupons int) {
	if ident.Customer == nil {
		return 0, 0, 0, 0, 0
	}
	companyID := ident.Employee.CompanyID
	customerID := ident.Customer.ID
	credit = ident.Customer.CreditLimit

	var init model.InitialBalance
	h.db.Where("company_id = ? AND biz_type = ? AND target_id = ?", companyID, "customer", customerID).
		First(&init)
	prepaid = init.Advance

	var periodSale, periodReturn, periodReceipt float64
	h.db.Model(&model.SalesOutStock{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "completed").
		Select("COALESCE(SUM(total_amount),0)").Scan(&periodSale)
	h.db.Model(&model.SalesReturn{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "completed").
		Select("COALESCE(SUM(total_amount),0)").Scan(&periodReturn)
	h.db.Model(&model.SalesReceipt{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "completed").
		Select("COALESCE(SUM(total_amount),0)").Scan(&periodReceipt)

	receivableBal := init.Receivable + periodSale - periodReturn - periodReceipt
	debt := receivableBal - prepaid
	if debt > 0 {
		payable = debt
	}

	h.db.Model(&model.PointFlow{}).
		Where("company_id = ? AND customer_id = ?", companyID, customerID).
		Select("COALESCE(SUM(change),0)").Scan(&points)

	var couponCount int64
	h.db.Model(&model.CouponGrant{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "unused").
		Count(&couponCount)
	coupons = int(couponCount)
	return
}

func (h *MallHandler) computeMallOrderCounts(ident *mallIdentity) mallOrderCounts {
	var counts mallOrderCounts
	if ident.Customer == nil {
		return counts
	}
	companyID := ident.Employee.CompanyID
	customerID := ident.Customer.ID

	h.db.Model(&model.MallOrder{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "pending").
		Count(&counts.PendingPay)
	h.db.Model(&model.MallOrder{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "paid").
		Count(&counts.PendingShip)
	h.db.Model(&model.MallOrder{}).
		Where("company_id = ? AND customer_id = ? AND status = ?", companyID, customerID, "shipped").
		Count(&counts.PendingReceive)

	var salesPay, salesAudit, salesShip int64
	h.db.Model(&model.SalesOrder{}).
		Where("company_id = ? AND customer_id = ? AND status <> ? AND paid_amount < total_amount AND total_amount > 0",
			companyID, customerID, "cancelled").
		Count(&salesPay)
	h.db.Model(&model.SalesOrder{}).
		Where("company_id = ? AND customer_id = ? AND status = ? AND (paid_amount >= total_amount OR total_amount = 0)",
			companyID, customerID, "draft").
		Count(&salesAudit)
	h.db.Model(&model.SalesOrder{}).
		Where("company_id = ? AND customer_id = ? AND status IN ? AND paid_amount >= total_amount",
			companyID, customerID, []string{"confirmed", "partial"}).
		Count(&salesShip)
	counts.PendingPay += salesPay
	counts.PendingAudit += salesAudit
	counts.PendingShip += salesShip

	h.db.Model(&model.SalesReturn{}).
		Where("company_id = ? AND customer_id = ?", companyID, customerID).
		Count(&counts.Returns)
	return counts
}

func mallSettingEnabled(db *gorm.DB, companyID uint, key, defaultVal string) bool {
	var item model.CompanySetting
	if err := db.Where("company_id = ? AND key = ?", companyID, key).First(&item).Error; err != nil {
		return defaultVal != "0"
	}
	val := strings.TrimSpace(item.Value)
	return val != "0" && !strings.EqualFold(val, "false")
}

// GetMallMe 小程序「我的」页聚合：身份、资产、订单计数
func (h *MallHandler) GetMallMe(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	payable, prepaid, credit, points, coupons := h.computeMallAssets(ident)
	counts := h.computeMallOrderCounts(ident)
	companyID := ident.Employee.CompanyID
	response.Ok(c, gin.H{
		"fontSize":    h.mallFontSize(ident),
		"name":        ident.Employee.Name,
		"phone":       ident.Employee.Phone,
		"avatar":      "",
		"companyName": ident.Company.Name,
		"accountName": ident.accountName(),
		"customerId":  ident.customerID(),
		"payable":     payable,
		"creditLimit": credit,
		"prepaid":     prepaid,
		"points":      points,
		"couponCount": coupons,
		"orderCounts": counts,
		"visibility": gin.H{
			"showPayable":          mallSettingEnabled(h.db, companyID, "mall.my.showPayable", "1"),
			"showCredit":           mallSettingEnabled(h.db, companyID, "mall.my.showCredit", "1"),
			"showPrepay":           mallSettingEnabled(h.db, companyID, "mall.my.showPrepay", "1"),
			"showPoints":           mallSettingEnabled(h.db, companyID, "mall.my.showPoints", "1"),
			"showCoupons":          mallSettingEnabled(h.db, companyID, "mall.my.showCoupons", "1"),
			"orderPendingPay":      mallSettingEnabled(h.db, companyID, "mall.my.orderPendingPay", "1"),
			"orderPendingAudit":    mallSettingEnabled(h.db, companyID, "mall.my.orderPendingAudit", "1"),
			"orderPendingDelivery": mallSettingEnabled(h.db, companyID, "mall.my.orderPendingDelivery", "1"),
			"orderPendingReceive":  mallSettingEnabled(h.db, companyID, "mall.my.orderPendingReceive", "1"),
			"orderReturns":         mallSettingEnabled(h.db, companyID, "mall.my.orderReturns", "1"),
			"svcPointMall":         mallSettingEnabled(h.db, companyID, "mall.my.svcPointMall", "1"),
			"svcCouponCenter":      mallSettingEnabled(h.db, companyID, "mall.my.svcCouponCenter", "1"),
			"svcStatement":         mallSettingEnabled(h.db, companyID, "mall.my.svcStatement", "1"),
			"svcFavorites":         mallSettingEnabled(h.db, companyID, "mall.my.svcFavorites", "1"),
			"svcInvoice":           mallSettingEnabled(h.db, companyID, "mall.my.svcInvoice", "1"),
			"svcAddress":           mallSettingEnabled(h.db, companyID, "mall.my.svcAddress", "1"),
			"svcDownload":          mallSettingEnabled(h.db, companyID, "mall.my.svcDownload", "1"),
		},
	})
}

type mallMeOrder struct {
	ID         uint      `json:"id"`
	Source     string    `json:"source"`
	BillNo     string    `json:"billNo"`
	BillDate   time.Time `json:"billDate"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	StatusText string    `json:"statusText"`
	Tab        string    `json:"tab"`
}

func mallMeOrderTabAndText(source, status string, paid, total float64) (tab, text string) {
	switch source {
	case "mall_order":
		switch status {
		case "pending":
			return "pendingPay", "待付款"
		case "paid":
			return "pendingShip", "待发货"
		case "shipped":
			return "pendingReceive", "待收货"
		case "completed":
			return "all", "已完成"
		case "cancelled":
			return "all", "已取消"
		}
	case "sales_order":
		if status == "cancelled" {
			return "all", "已取消"
		}
		if total > 0 && paid < total {
			return "pendingPay", "待付款"
		}
		if status == "draft" {
			return "pendingAudit", "待审核"
		}
		if status == "confirmed" || status == "partial" {
			return "pendingShip", "待发货"
		}
		if status == "completed" {
			return "all", "已完成"
		}
	case "sales_return":
		if status == "completed" {
			return "returns", "已完成"
		}
		return "returns", "待审核"
	}
	return "all", status
}

// ListMallMeOrders 当前客户在「我的订单」各状态下的单据
func (h *MallHandler) ListMallMeOrders(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	tab := c.DefaultQuery("tab", "all")

	list := make([]mallMeOrder, 0)
	if ident.Customer != nil {
		companyID := ident.Employee.CompanyID
		customerID := ident.Customer.ID

		var mallOrders []model.MallOrder
		h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
			Order("id DESC").Find(&mallOrders)
		for _, o := range mallOrders {
			t, text := mallMeOrderTabAndText("mall_order", o.Status, 0, o.TotalAmount)
			if tab == "all" || t == tab {
				amt := o.TotalAmount
				if amt == 0 {
					amt = o.Amount
				}
				list = append(list, mallMeOrder{
					ID: o.ID, Source: "mall_order", BillNo: o.OrderNo, BillDate: o.OrderDate,
					Amount: amt, Status: o.Status, StatusText: text, Tab: t,
				})
			}
		}

		var salesOrders []model.SalesOrder
		h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
			Order("id DESC").Find(&salesOrders)
		for _, o := range salesOrders {
			t, text := mallMeOrderTabAndText("sales_order", o.Status, o.PaidAmount, o.TotalAmount)
			if tab == "all" || t == tab {
				list = append(list, mallMeOrder{
					ID: o.ID, Source: "sales_order", BillNo: o.OrderNo, BillDate: o.OrderDate,
					Amount: o.TotalAmount, Status: o.Status, StatusText: text, Tab: t,
				})
			}
		}

		if tab == "all" || tab == "returns" {
			var returns []model.SalesReturn
			h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
				Order("id DESC").Find(&returns)
			for _, o := range returns {
				t, text := mallMeOrderTabAndText("sales_return", o.Status, 0, o.TotalAmount)
				list = append(list, mallMeOrder{
					ID: o.ID, Source: "sales_return", BillNo: o.BillNo, BillDate: o.BillDate,
					Amount: o.TotalAmount, Status: o.Status, StatusText: text, Tab: t,
				})
			}
		}
	}

	total := len(list)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	response.OkWithPage(c, list[start:end], page, pageSize, total)
}

// GetMallStatement 往来对账：当前客户的应收/预收及近期出入单据
func (h *MallHandler) GetMallStatement(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	payable, prepaid, credit, _, _ := h.computeMallAssets(ident)
	items := make([]gin.H, 0)
	if ident.Customer != nil {
		companyID := ident.Employee.CompanyID
		customerID := ident.Customer.ID
		var outstocks []model.SalesOutStock
		h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
			Order("bill_date DESC, id DESC").Limit(50).Find(&outstocks)
		for _, b := range outstocks {
			items = append(items, gin.H{
				"id": b.ID, "source": "sales_outstock", "billNo": b.BillNo,
				"billDate": b.BillDate, "amount": b.TotalAmount, "status": b.Status, "type": "销售出库",
			})
		}
		var receipts []model.SalesReceipt
		h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
			Order("bill_date DESC, id DESC").Limit(50).Find(&receipts)
		for _, b := range receipts {
			items = append(items, gin.H{
				"id": b.ID, "source": "sales_receipt", "billNo": b.BillNo,
				"billDate": b.BillDate, "amount": b.TotalAmount, "status": b.Status, "type": "收款",
			})
		}
		var returns []model.SalesReturn
		h.db.Where("company_id = ? AND customer_id = ?", companyID, customerID).
			Order("bill_date DESC, id DESC").Limit(50).Find(&returns)
		for _, b := range returns {
			items = append(items, gin.H{
				"id": b.ID, "source": "sales_return", "billNo": b.BillNo,
				"billDate": b.BillDate, "amount": b.TotalAmount, "status": b.Status, "type": "销售退货",
			})
		}
	}
	response.Ok(c, gin.H{
		"customerId":  ident.customerID(),
		"accountName": ident.accountName(),
		"payable":     payable,
		"prepaid":     prepaid,
		"creditLimit": credit,
		"items":       items,
	})
}

func (h *MallHandler) ListMallDownloads(c *gin.Context) {
	if _, ok := h.loadMallIdentity(c); !ok {
		return
	}
	response.OkWithPage(c, []any{}, 1, 20, 0)
}

func (h *MallHandler) ListMallCoupons(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	scope := c.DefaultQuery("scope", "available")
	companyID := ident.Employee.CompanyID
	now := time.Now()

	if scope == "mine" {
		if ident.Customer == nil {
			response.Ok(c, []any{})
			return
		}
		type row struct {
			ID         uint       `json:"id"`
			CouponID   uint       `json:"couponId"`
			Name       string     `json:"name"`
			FaceValue  float64    `json:"faceValue"`
			MinAmount  float64    `json:"minAmount"`
			Status     string     `json:"status"`
			ReceivedAt time.Time  `json:"receivedAt"`
			ValidStart *time.Time `json:"validStart"`
			ValidEnd   *time.Time `json:"validEnd"`
		}
		var rows []row
		h.db.Table("coupon_grants").
			Select("coupon_grants.id, coupon_grants.coupon_id, coupons.name, coupons.face_value, coupons.min_amount, coupon_grants.status, coupon_grants.received_at, coupons.valid_start, coupons.valid_end").
			Joins("JOIN coupons ON coupons.id = coupon_grants.coupon_id").
			Where("coupon_grants.company_id = ? AND coupon_grants.customer_id = ?", companyID, ident.customerID()).
			Order("coupon_grants.id DESC").
			Scan(&rows)
		if rows == nil {
			rows = []row{}
		}
		response.Ok(c, rows)
		return
	}

	var list []model.Coupon
	q := h.db.Where("company_id = ? AND status = 1", companyID)
	q.Order("sort ASC, id DESC").Find(&list)
	out := make([]gin.H, 0, len(list))
	for _, cp := range list {
		if cp.ValidEnd != nil && now.After(cp.ValidEnd.Add(24*time.Hour)) {
			continue
		}
		claimed := false
		if ident.Customer != nil {
			var n int64
			h.db.Model(&model.CouponGrant{}).
				Where("company_id = ? AND coupon_id = ? AND customer_id = ?", companyID, cp.ID, ident.customerID()).
				Count(&n)
			claimed = n > 0
		}
		out = append(out, gin.H{
			"id": cp.ID, "name": cp.Name, "faceValue": cp.FaceValue, "minAmount": cp.MinAmount,
			"validStart": cp.ValidStart, "validEnd": cp.ValidEnd, "claimed": claimed,
		})
	}
	response.Ok(c, out)
}

func (h *MallHandler) ClaimMallCoupon(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	if ident.Customer == nil {
		response.Fail(c, 4000, "当前账号未绑定客户，无法领券")
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	companyID := ident.Employee.CompanyID
	var cp model.Coupon
	if err := h.db.Where("id = ? AND company_id = ? AND status = 1", id, companyID).First(&cp).Error; err != nil {
		response.Fail(c, 4004, "优惠券不存在或已停用")
		return
	}
	var exist int64
	h.db.Model(&model.CouponGrant{}).
		Where("company_id = ? AND coupon_id = ? AND customer_id = ?", companyID, cp.ID, ident.customerID()).
		Count(&exist)
	if exist > 0 {
		response.Fail(c, 4000, "已领取过该优惠券")
		return
	}
	if cp.TotalQty > 0 {
		var received int64
		h.db.Model(&model.CouponGrant{}).Where("company_id = ? AND coupon_id = ?", companyID, cp.ID).Count(&received)
		if int(received) >= cp.TotalQty {
			response.Fail(c, 4000, "超出优惠券发放总量")
			return
		}
	}
	g := model.CouponGrant{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: companyID},
		CouponID:             cp.ID,
		CustomerID:           ident.customerID(),
		Status:               "unused",
		ReceivedAt:           time.Now(),
	}
	if err := h.db.Create(&g).Error; err != nil {
		response.ServerError(c, "领取失败")
		return
	}
	response.Ok(c, g)
}

func (h *MallHandler) ListMallPointExchanges(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	_, _, _, points, _ := h.computeMallAssets(ident)
	type row struct {
		ID        uint   `json:"id"`
		ProductID uint   `json:"productId"`
		Product   string `json:"product"`
		Code      string `json:"code"`
		Image     string `json:"image"`
		Points    int    `json:"points"`
		Enabled   bool   `json:"enabled"`
	}
	var rows []row
	h.db.Table("point_exchanges").
		Select("point_exchanges.id, point_exchanges.product_id, products.name AS product, products.code, products.image, point_exchanges.points, point_exchanges.enabled").
		Joins("LEFT JOIN products ON products.id = point_exchanges.product_id").
		Where("point_exchanges.company_id = ? AND point_exchanges.enabled = ?", ident.Employee.CompanyID, true).
		Order("point_exchanges.sort ASC, point_exchanges.id DESC").
		Scan(&rows)
	if rows == nil {
		rows = []row{}
	}
	response.Ok(c, gin.H{"points": points, "list": rows})
}

type mallAddressReq struct {
	Name      string `json:"name" binding:"required,max=64"`
	Phone     string `json:"phone" binding:"required,max=20"`
	Region    string `json:"region"`
	Address   string `json:"address" binding:"required,max=255"`
	IsDefault int8   `json:"isDefault"`
}

func (h *MallHandler) ListMallAddresses(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var list []model.MallAddress
	h.mallScope(ident).Order("is_default DESC, id DESC").Find(&list)
	if list == nil {
		list = []model.MallAddress{}
	}
	response.Ok(c, list)
}

func (h *MallHandler) CreateMallAddress(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var req mallAddressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	addr := model.MallAddress{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: ident.Employee.CompanyID},
		CustomerID:           ident.customerID(),
		OperatorID:           ident.Employee.ID,
		Name:                 req.Name,
		Phone:                req.Phone,
		Region:               req.Region,
		Address:              req.Address,
		IsDefault:            req.IsDefault,
	}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if req.IsDefault == 1 {
			if err := h.clearDefaultAddress(tx, ident); err != nil {
				return err
			}
		}
		return tx.Create(&addr).Error
	}); err != nil {
		response.ServerError(c, "保存失败")
		return
	}
	response.Ok(c, addr)
}

func (h *MallHandler) UpdateMallAddress(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	var req mallAddressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	var addr model.MallAddress
	if err := h.mallScope(ident).Where("id = ?", id).First(&addr).Error; err != nil {
		response.NotFound(c, "地址不存在")
		return
	}
	addr.Name = req.Name
	addr.Phone = req.Phone
	addr.Region = req.Region
	addr.Address = req.Address
	addr.IsDefault = req.IsDefault
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if req.IsDefault == 1 {
			if err := h.clearDefaultAddress(tx, ident); err != nil {
				return err
			}
		}
		return tx.Save(&addr).Error
	}); err != nil {
		response.ServerError(c, "保存失败")
		return
	}
	response.Ok(c, addr)
}

func (h *MallHandler) DeleteMallAddress(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	res := h.mallScope(ident).Delete(&model.MallAddress{}, id)
	if res.Error != nil {
		response.ServerError(c, "删除失败")
		return
	}
	if res.RowsAffected == 0 {
		response.NotFound(c, "地址不存在")
		return
	}
	response.OkWithMessage(c, "已删除", nil)
}

func (h *MallHandler) clearDefaultAddress(tx *gorm.DB, ident *mallIdentity) error {
	return tx.Model(&model.MallAddress{}).
		Where("company_id = ? AND operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID).
		Update("is_default", 0).Error
}

type mallInvoiceReq struct {
	TitleType   string `json:"titleType"`
	Title       string `json:"title" binding:"required,max=128"`
	TaxNo       string `json:"taxNo"`
	BankName    string `json:"bankName"`
	BankAccount string `json:"bankAccount"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	IsDefault   int8   `json:"isDefault"`
}

func (h *MallHandler) ListMallInvoices(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var list []model.MallInvoice
	h.mallScope(ident).Order("is_default DESC, id DESC").Find(&list)
	if list == nil {
		list = []model.MallInvoice{}
	}
	response.Ok(c, list)
}

func (h *MallHandler) CreateMallInvoice(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var req mallInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	if req.TitleType == "" {
		req.TitleType = "company"
	}
	inv := model.MallInvoice{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: ident.Employee.CompanyID},
		CustomerID:           ident.customerID(),
		OperatorID:           ident.Employee.ID,
		TitleType:            req.TitleType,
		Title:                req.Title,
		TaxNo:                req.TaxNo,
		BankName:             req.BankName,
		BankAccount:          req.BankAccount,
		Address:              req.Address,
		Phone:                req.Phone,
		IsDefault:            req.IsDefault,
	}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if req.IsDefault == 1 {
			if err := h.clearDefaultInvoice(tx, ident); err != nil {
				return err
			}
		}
		return tx.Create(&inv).Error
	}); err != nil {
		response.ServerError(c, "保存失败")
		return
	}
	response.Ok(c, inv)
}

func (h *MallHandler) UpdateMallInvoice(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	var req mallInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	if req.TitleType == "" {
		req.TitleType = "company"
	}
	var inv model.MallInvoice
	if err := h.mallScope(ident).Where("id = ?", id).First(&inv).Error; err != nil {
		response.NotFound(c, "发票信息不存在")
		return
	}
	inv.TitleType = req.TitleType
	inv.Title = req.Title
	inv.TaxNo = req.TaxNo
	inv.BankName = req.BankName
	inv.BankAccount = req.BankAccount
	inv.Address = req.Address
	inv.Phone = req.Phone
	inv.IsDefault = req.IsDefault
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if req.IsDefault == 1 {
			if err := h.clearDefaultInvoice(tx, ident); err != nil {
				return err
			}
		}
		return tx.Save(&inv).Error
	}); err != nil {
		response.ServerError(c, "保存失败")
		return
	}
	response.Ok(c, inv)
}

func (h *MallHandler) DeleteMallInvoice(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	res := h.mallScope(ident).Delete(&model.MallInvoice{}, id)
	if res.Error != nil {
		response.ServerError(c, "删除失败")
		return
	}
	if res.RowsAffected == 0 {
		response.NotFound(c, "发票信息不存在")
		return
	}
	response.OkWithMessage(c, "已删除", nil)
}

func (h *MallHandler) clearDefaultInvoice(tx *gorm.DB, ident *mallIdentity) error {
	return tx.Model(&model.MallInvoice{}).
		Where("company_id = ? AND operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID).
		Update("is_default", 0).Error
}

func (h *MallHandler) ListMallFavorites(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	type row struct {
		ID            uint    `json:"id"`
		ProductID     uint    `json:"productId"`
		Name          string  `json:"name"`
		Code          string  `json:"code"`
		Image         string  `json:"image"`
		Specification string  `json:"specification"`
		PurchasePrice float64 `json:"purchasePrice"`
		RetailPrice   float64 `json:"retailPrice"`
	}
	var rows []row
	q := h.db.Table("mall_favorites").
		Select("mall_favorites.id, mall_favorites.product_id, products.name, products.code, products.image, products.specification, products.purchase_price, products.retail_price").
		Joins("LEFT JOIN products ON products.id = mall_favorites.product_id").
		Where("mall_favorites.company_id = ? AND mall_favorites.operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID)
	if ident.customerID() > 0 {
		q = h.db.Table("mall_favorites").
			Select("mall_favorites.id, mall_favorites.product_id, products.name, products.code, products.image, products.specification, products.purchase_price, products.retail_price").
			Joins("LEFT JOIN products ON products.id = mall_favorites.product_id").
			Where("mall_favorites.company_id = ? AND (mall_favorites.customer_id = ? OR (mall_favorites.customer_id = 0 AND mall_favorites.operator_id = ?))",
				ident.Employee.CompanyID, ident.customerID(), ident.Employee.ID)
	}
	q.Order("mall_favorites.id DESC").Scan(&rows)
	if rows == nil {
		rows = []row{}
	}
	response.Ok(c, rows)
}

func (h *MallHandler) AddMallFavorite(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var req struct {
		ProductID uint `json:"productId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	var product model.Product
	if err := h.db.Where("id = ? AND company_id = ?", req.ProductID, ident.Employee.CompanyID).First(&product).Error; err != nil {
		response.NotFound(c, "商品不存在")
		return
	}
	var exist model.MallFavorite
	err := h.db.Where("company_id = ? AND operator_id = ? AND product_id = ? AND customer_id = ?",
		ident.Employee.CompanyID, ident.Employee.ID, req.ProductID, ident.customerID()).
		First(&exist).Error
	if err == nil {
		response.Ok(c, exist)
		return
	}
	fav := model.MallFavorite{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: ident.Employee.CompanyID},
		CustomerID:           ident.customerID(),
		OperatorID:           ident.Employee.ID,
		ProductID:            req.ProductID,
	}
	if err := h.db.Create(&fav).Error; err != nil {
		response.ServerError(c, "收藏失败")
		return
	}
	response.Ok(c, fav)
}

func (h *MallHandler) DeleteMallFavorite(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID 格式错误")
		return
	}
	res := h.mallScope(ident).Delete(&model.MallFavorite{}, id)
	if res.Error != nil {
		response.ServerError(c, "取消收藏失败")
		return
	}
	if res.RowsAffected == 0 {
		response.NotFound(c, "收藏不存在")
		return
	}
	response.OkWithMessage(c, "已取消收藏", nil)
}

func (h *MallHandler) mallFontSize(ident *mallIdentity) string {
	var s model.MallUserSetting
	err := h.db.Where("company_id = ? AND operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID).
		First(&s).Error
	if err != nil || (s.FontSize != "normal" && s.FontSize != "large") {
		return "normal"
	}
	return s.FontSize
}

// PutMallMeSettings 保存当前用户的「我的设置」
func (h *MallHandler) PutMallMeSettings(c *gin.Context) {
	ident, ok := h.loadMallIdentity(c)
	if !ok {
		return
	}
	var req struct {
		FontSize string `json:"fontSize"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}
	if req.FontSize != "normal" && req.FontSize != "large" {
		response.BadRequest(c, "fontSize 只能是 normal 或 large")
		return
	}
	var s model.MallUserSetting
	err := h.db.Where("company_id = ? AND operator_id = ?", ident.Employee.CompanyID, ident.Employee.ID).
		First(&s).Error
	if err != nil {
		s = model.MallUserSetting{
			BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: ident.Employee.CompanyID},
			OperatorID:           ident.Employee.ID,
			FontSize:             req.FontSize,
		}
		if err := h.db.Create(&s).Error; err != nil {
			response.ServerError(c, "保存失败")
			return
		}
	} else {
		s.FontSize = req.FontSize
		if err := h.db.Save(&s).Error; err != nil {
			response.ServerError(c, "保存失败")
			return
		}
	}
	response.Ok(c, gin.H{"fontSize": s.FontSize})
}
