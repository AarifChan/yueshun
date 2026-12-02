package model

// MallAddress 小程序收货地址
type MallAddress struct {
	BaseModelWithCompany
	CustomerID uint   `json:"customerId" gorm:"index;default:0"`
	OperatorID uint   `json:"operatorId" gorm:"index;not null"`
	Name       string `json:"name" gorm:"size:64;not null"`
	Phone      string `json:"phone" gorm:"size:20;not null"`
	Region     string `json:"region" gorm:"size:128"`
	Address    string `json:"address" gorm:"size:255;not null"`
	IsDefault  int8   `json:"isDefault" gorm:"default:0"`
}

func (MallAddress) TableName() string { return "mall_addresses" }

// MallInvoice 小程序发票信息
type MallInvoice struct {
	BaseModelWithCompany
	CustomerID  uint   `json:"customerId" gorm:"index;default:0"`
	OperatorID  uint   `json:"operatorId" gorm:"index;not null"`
	TitleType   string `json:"titleType" gorm:"size:20;default:company;comment:company企业 personal个人"`
	Title       string `json:"title" gorm:"size:128;not null"`
	TaxNo       string `json:"taxNo" gorm:"size:64"`
	BankName    string `json:"bankName" gorm:"size:128"`
	BankAccount string `json:"bankAccount" gorm:"size:64"`
	Address     string `json:"address" gorm:"size:255"`
	Phone       string `json:"phone" gorm:"size:20"`
	IsDefault   int8   `json:"isDefault" gorm:"default:0"`
}

func (MallInvoice) TableName() string { return "mall_invoices" }

// MallFavorite 小程序收藏商品
type MallFavorite struct {
	BaseModelWithCompany
	CustomerID uint `json:"customerId" gorm:"index;default:0;uniqueIndex:uniq_mall_fav,priority:2"`
	OperatorID uint `json:"operatorId" gorm:"index;not null;uniqueIndex:uniq_mall_fav,priority:3"`
	ProductID  uint `json:"productId" gorm:"index;not null;uniqueIndex:uniq_mall_fav,priority:4"`
}

func (MallFavorite) TableName() string { return "mall_favorites" }

// MallUserSetting 小程序「我的」个人设置（如商品字体大小）
type MallUserSetting struct {
	BaseModelWithCompany
	OperatorID uint   `json:"operatorId" gorm:"not null;uniqueIndex:uniq_mall_user_setting,priority:2"`
	FontSize   string `json:"fontSize" gorm:"size:16;default:normal;comment:normal正常 large偏大"`
}

func (MallUserSetting) TableName() string { return "mall_user_settings" }
