package handler

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"
	"zhizhang-server/internal/model"
)

func setupNumberingDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupTestDB(t)
	if err := db.AutoMigrate(&model.CompanySetting{}); err != nil {
		t.Fatal(err)
	}
	// 编号查询走 raw table，手工建最小表即可
	for _, ddl := range []string{
		"CREATE TABLE test_products (company_id INTEGER, code TEXT)",
		"CREATE TABLE test_bills (company_id INTEGER, bill_no TEXT)",
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func seedSetting(t *testing.T, db *gorm.DB, companyID uint, key, value string) {
	t.Helper()
	var s model.CompanySetting
	if err := db.Where("company_id = ? AND key = ?", companyID, key).First(&s).Error; err == nil {
		if err := db.Model(&s).Update("value", value).Error; err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := db.Create(&model.CompanySetting{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: companyID},
		Key:                  key, Value: value,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func TestRenderNoTemplate(t *testing.T) {
	tm := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	cases := map[string]string{
		"SP{y2}{m2}":    "SP2612",
		"KH{y}{m2}{d2}": "KH20261201",
		"SP":            "SP",
		"G{y2}":         "G26",
	}
	for in, want := range cases {
		if got := renderNoTemplate(in, tm); got != want {
			t.Errorf("renderNoTemplate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNextTemplatedCode(t *testing.T) {
	db := setupNumberingDB(t)
	companyID := uint(1)
	tm := time.Now()
	month := tm.Format("06") + tm.Format("01")

	// 空表从 1 开始，6 位补零
	got := nextTemplatedCode(db, "test_products", "code", companyID, "SP{y2}{m2}", 6, tm)
	if want := "SP" + month + "000001"; got != want {
		t.Fatalf("first code = %q, want %q", got, want)
	}

	// 同前缀内 MAX 递增
	if err := db.Exec("INSERT INTO test_products (company_id, code) VALUES (?, ?)", companyID, "SP"+month+"000005").Error; err != nil {
		t.Fatal(err)
	}
	got = nextTemplatedCode(db, "test_products", "code", companyID, "SP{y2}{m2}", 6, tm)
	if want := "SP" + month + "000006"; got != want {
		t.Fatalf("next code = %q, want %q", got, want)
	}

	// 流水号长度 0 不补零
	got = nextTemplatedCode(db, "test_products", "code", companyID, "SP{y2}{m2}", 0, tm)
	if want := "SP" + month + "6"; got != want {
		t.Fatalf("no-pad code = %q, want %q", got, want)
	}

	// 其他公司互不影响
	if err := db.Exec("INSERT INTO test_products (company_id, code) VALUES (?, ?)", 2, "SP"+month+"000099").Error; err != nil {
		t.Fatal(err)
	}
	got = nextTemplatedCode(db, "test_products", "code", companyID, "SP{y2}{m2}", 6, tm)
	if want := "SP" + month + "000006"; got != want {
		t.Fatalf("company-isolated code = %q, want %q", got, want)
	}
}

func TestNextBillNo(t *testing.T) {
	db := setupNumberingDB(t)
	companyID := uint(1)
	tm := time.Now()
	day := tm.Format("20060102")

	// 默认设置：类型前缀 + 按日 + 4 位流水
	got := nextBillNo(db, companyID, "test_bills", "XS", tm)
	if want := fmt.Sprintf("XS-%s-0001", day); got != want {
		t.Fatalf("first bill no = %q, want %q", got, want)
	}
	if err := db.Exec("INSERT INTO test_bills (company_id, bill_no) VALUES (?, ?)", companyID, fmt.Sprintf("XS-%s-0003", day)).Error; err != nil {
		t.Fatal(err)
	}
	got = nextBillNo(db, companyID, "test_bills", "XS", tm)
	if want := fmt.Sprintf("XS-%s-0004", day); got != want {
		t.Fatalf("next bill no = %q, want %q", got, want)
	}

	// 无前缀 + 按月 + 6 位流水
	seedSetting(t, db, companyID, "sn.bill.prefixMode", "none")
	seedSetting(t, db, companyID, "sn.bill.serialGroup", "month")
	seedSetting(t, db, companyID, "sn.bill.seqLen", "6")
	got = nextBillNo(db, companyID, "test_bills", "XS", tm)
	if want := tm.Format("200601") + "-000001"; got != want {
		t.Fatalf("monthly bill no = %q, want %q", got, want)
	}

	// 一直累加：只有流水号
	seedSetting(t, db, companyID, "sn.bill.serialGroup", "global")
	got = nextBillNo(db, companyID, "test_bills", "XS", tm)
	if got != "000001" {
		t.Fatalf("global bill no = %q, want %q", got, "000001")
	}
}

func TestNextEmployeeCode(t *testing.T) {
	db := setupNumberingDB(t)
	companyID := uint(1)
	company := model.Company{Name: "测试", Code: "T"}
	if err := db.Create(&company).Error; err != nil {
		t.Fatal(err)
	}
	companyID = company.ID
	st := loadNumberingSettings(db, companyID)

	// 默认：初始值 1000、递增量 1、无流水号长度 → 1001
	if got := nextEmployeeCode(db, companyID, st, time.Now()); got != "1001" {
		t.Fatalf("first employee code = %q, want 1001", got)
	}

	// 已有 1005 → 1006
	dept := model.Department{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: companyID}, Name: "D", Code: "D"}
	role := model.Role{BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: companyID}, Name: "R", Code: "R"}
	if err := db.Create(&dept).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	emp := model.Employee{
		BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: companyID},
		DeptID:               dept.ID, RoleID: role.ID,
		Username: "u1005", Name: "E", Phone: "13800001005", Code: "1005",
	}
	if err := db.Create(&emp).Error; err != nil {
		t.Fatal(err)
	}
	if got := nextEmployeeCode(db, companyID, st, time.Now()); got != "1006" {
		t.Fatalf("next employee code = %q, want 1006", got)
	}

	// 前缀 + 日期 + 流水号长度 4
	seedSetting(t, db, companyID, "sn.employee.prefix", "YG")
	seedSetting(t, db, companyID, "sn.employee.withDate", "1")
	seedSetting(t, db, companyID, "sn.employee.seqLen", "4")
	st = loadNumberingSettings(db, companyID)
	got := nextEmployeeCode(db, companyID, st, time.Now())
	want := "YG" + time.Now().Format("20060102") + "1001"
	if got != want {
		t.Fatalf("prefixed employee code = %q, want %q", got, want)
	}
}

func TestFormatSeqAndTrailingSeq(t *testing.T) {
	if got := formatSeq(7, 4); got != "0007" {
		t.Errorf("formatSeq(7,4) = %q", got)
	}
	if got := formatSeq(7, 0); got != "7" {
		t.Errorf("formatSeq(7,0) = %q", got)
	}
	if got := trailingSeq("XS-20261201-0007"); got != 7 {
		t.Errorf("trailingSeq = %d", got)
	}
	if got := trailingSeq("NO_DIGITS"); got != 0 {
		t.Errorf("trailingSeq no digits = %d", got)
	}
}
