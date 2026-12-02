package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"zhizhang-server/internal/model"
)

// mallWarehouseStock 详情页发货仓库选项（含该仓库库存）
type mallWarehouseStock struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Stock float64 `json:"stock"`
}

// mallSeckill 仅在该商品明确参与且进行中的限时特价时返回
type mallSeckill struct {
	ID      uint      `json:"id"`
	Name    string    `json:"name"`
	StartAt time.Time `json:"startAt"`
	EndAt   time.Time `json:"endAt"`
}

// mallProductSpec 规格行补上详情页需要的价格、库存；库存目前只有商品+仓库维度，各规格共用
type mallProductSpec struct {
	model.ProductSpecItem
	Price float64 `json:"price"`
	Stock float64 `json:"stock"`
	Unit  string  `json:"unit"`
	Image string  `json:"image"`
}

// mallProductDetailExtras 为 GET /products/:id 补充商城详情字段，不影响原有 product/units/specItems。
func (h *ProductHandler) mallProductDetailExtras(
	companyID, productID uint,
	product model.Product,
	units []model.ProductUnit,
	specItems []model.ProductSpecItem,
	totalStock float64,
) gin.H {
	defaultPrice := lookupDefaultPrice(h.db, companyID, productID)
	salesQty := lookupSalesQty(h.db, companyID, productID)
	warehouses := lookupProductWarehouses(h.db, companyID, productID, product.WarehouseID)
	warehouseName := ""
	if product.WarehouseID > 0 {
		for _, w := range warehouses {
			if w.ID == product.WarehouseID {
				warehouseName = w.Name
				break
			}
		}
		if warehouseName == "" {
			var w model.Warehouse
			if err := h.db.Where("id = ? AND company_id = ?", product.WarehouseID, companyID).First(&w).Error; err == nil {
				warehouseName = w.Name
			}
		}
	}
	if warehouseName == "" && len(warehouses) > 0 {
		warehouseName = warehouses[0].Name
	}

	price := pickMallPrice(defaultPrice, product, units)
	specs := make([]mallProductSpec, 0, len(specItems))
	for _, item := range specItems {
		specs = append(specs, mallProductSpec{
			ProductSpecItem: item,
			Price:           price,
			Stock:           totalStock,
			Unit:            product.Unit,
			Image:           "",
		})
	}

	mainImages := make([]string, 0)
	if strings.TrimSpace(product.Image) != "" {
		mainImages = append(mainImages, product.Image)
	}
	specImages := make([]string, 0)

	return gin.H{
		"categoryName":  lookupName(h.db, &model.ProductCategory{}, product.CategoryID, companyID),
		"brandName":     lookupName(h.db, &model.Brand{}, product.BrandID, companyID),
		"warehouseName": warehouseName,
		"warehouses":    warehouses,
		"salesQty":      salesQty,
		"defaultPrice":  defaultPrice,
		"mainImages":    mainImages,
		"specImages":    specImages,
		"seckill":       lookupActiveSeckill(h.db, companyID, productID, time.Now()),
		"specs":         specs,
	}
}

func lookupName(db *gorm.DB, modelPtr interface{}, id, companyID uint) string {
	if id == 0 {
		return ""
	}
	var name string
	db.Model(modelPtr).Where("id = ? AND company_id = ?", id, companyID).Select("name").Scan(&name)
	return name
}

func lookupDefaultPrice(db *gorm.DB, companyID, productID uint) float64 {
	var levelID uint
	db.Model(&model.PriceLevel{}).Where("company_id = ? AND is_default = ?", companyID, true).Select("id").Scan(&levelID)
	if levelID == 0 {
		return 0
	}
	var price float64
	db.Model(&model.ProductPrice{}).
		Where("product_id = ? AND unit_id = 0 AND level_id = ? AND customer_id = 0", productID, levelID).
		Select("price").Limit(1).Scan(&price)
	return price
}

func lookupSalesQty(db *gorm.DB, companyID, productID uint) float64 {
	var salesQty float64
	db.Model(&model.SalesOutStockItem{}).
		Joins("JOIN sales_out_stocks so ON so.id = sales_out_stock_items.out_stock_id AND so.deleted_at IS NULL").
		Where("sales_out_stock_items.product_id = ? AND so.company_id = ? AND so.status = ?", productID, companyID, "completed").
		Select("COALESCE(SUM(sales_out_stock_items.quantity), 0)").
		Scan(&salesQty)
	return salesQty
}

func lookupProductWarehouses(db *gorm.DB, companyID, productID, designatedID uint) []mallWarehouseStock {
	type row struct {
		ID    uint
		Name  string
		Stock float64
	}
	var rows []row
	db.Table("warehouses").
		Select("warehouses.id, warehouses.name, COALESCE(stocks.quantity, 0) AS stock").
		Joins("LEFT JOIN stocks ON stocks.warehouse_id = warehouses.id AND stocks.product_id = ? AND stocks.company_id = ? AND stocks.deleted_at IS NULL", productID, companyID).
		Where("warehouses.company_id = ? AND warehouses.status = 1 AND warehouses.deleted_at IS NULL", companyID).
		Where("stocks.id IS NOT NULL OR warehouses.id = ?", designatedID).
		Order("warehouses.id ASC").
		Scan(&rows)

	list := make([]mallWarehouseStock, 0, len(rows))
	seen := map[uint]bool{}
	for _, r := range rows {
		if r.ID == 0 || seen[r.ID] {
			continue
		}
		seen[r.ID] = true
		list = append(list, mallWarehouseStock{ID: r.ID, Name: r.Name, Stock: r.Stock})
	}
	if designatedID > 0 && !seen[designatedID] {
		var w model.Warehouse
		if err := db.Where("id = ? AND company_id = ?", designatedID, companyID).First(&w).Error; err == nil {
			list = append([]mallWarehouseStock{{ID: w.ID, Name: w.Name, Stock: 0}}, list...)
		}
	}
	return list
}

func lookupActiveSeckill(db *gorm.DB, companyID, productID uint, now time.Time) *mallSeckill {
	var list []model.Promotion
	db.Where("company_id = ? AND type = ? AND status = 1 AND start_at <= ? AND end_at >= ?",
		companyID, "seckill", now, now).
		Order("sort ASC, id DESC").
		Find(&list)
	for _, p := range list {
		if promotionIncludesProduct(p.ProductIDs, productID) {
			return &mallSeckill{ID: p.ID, Name: p.Name, StartAt: p.StartAt, EndAt: p.EndAt}
		}
	}
	return nil
}

// promotionIncludesProduct 只有商品 ID 被明确写进活动 productIds 才算参与。
// 空名单在模型注释里表示“全部商品”，但详情页倒计时不能因此给所有商品假造特价条。
func promotionIncludesProduct(productIDs string, productID uint) bool {
	raw := strings.TrimSpace(productIDs)
	if raw == "" || productID == 0 {
		return false
	}
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err == nil && uint(id) == productID {
			return true
		}
	}
	return false
}

func pickMallPrice(defaultPrice float64, product model.Product, units []model.ProductUnit) float64 {
	if defaultPrice > 0 {
		return defaultPrice
	}
	if product.RetailPrice > 0 {
		return product.RetailPrice
	}
	for _, u := range units {
		if u.DefaultSale == 1 || u.IsDefault {
			if u.DefaultPrice > 0 {
				return u.DefaultPrice
			}
			if u.RetailPrice > 0 {
				return u.RetailPrice
			}
		}
	}
	for _, u := range units {
		if u.DefaultPrice > 0 {
			return u.DefaultPrice
		}
		if u.RetailPrice > 0 {
			return u.RetailPrice
		}
	}
	return 0
}
