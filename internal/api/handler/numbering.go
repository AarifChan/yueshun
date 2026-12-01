package handler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"zhizhang-server/internal/model"
)

// ==================== 编号规则 ====================
// 编号设置统一存 company_settings，键前缀 sn.：
//   sn.{product|customer|supplier|approval}.auto / .prefix / .seqLen
//   sn.employee.auto / .prefix / .withDate / .initial / .step / .seqLen
//   sn.bill.prefixMode(type|none) / .timeMode(record|system) / .serialGroup(day|month|global) / .seqLen
// 前缀模板占位符：{y} 四位年份 {y2} 两位年份 {m2} 两位月份 {d2} 两位日期

type numberingSettings map[string]string

// loadNumberingSettings 读取本公司编号相关设置
func loadNumberingSettings(db *gorm.DB, companyID uint) numberingSettings {
	var list []model.CompanySetting
	db.Where("company_id = ? AND key LIKE ?", companyID, "sn.%").Find(&list)
	m := make(numberingSettings, len(list))
	for _, s := range list {
		m[s.Key] = s.Value
	}
	return m
}

func (m numberingSettings) get(key, def string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return def
}

func (m numberingSettings) getInt(key string, def int) int {
	if v, err := strconv.Atoi(m.get(key, "")); err == nil {
		return v
	}
	return def
}

// renderNoTemplate 渲染编号前缀模板中的日期占位符
func renderNoTemplate(tmpl string, t time.Time) string {
	return strings.NewReplacer(
		"{y}", t.Format("2006"),
		"{y2}", t.Format("06"),
		"{m2}", t.Format("01"),
		"{d2}", t.Format("02"),
	).Replace(tmpl)
}

func formatSeq(n, width int) string {
	if width <= 0 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%0*d", width, n)
}

// maxCodeWithPrefix 取前缀范围内最大编码（先比长度再比字典序，兼容流水号位数调大）
func maxCodeWithPrefix(db *gorm.DB, table, column string, companyID uint, prefix string) string {
	query := db.Table(table).Where("company_id = ?", companyID)
	if prefix != "" {
		query = query.Where(column+" LIKE ?", prefix+"%")
	}
	var code string
	query.Select(column).Order("LENGTH(" + column + ") DESC").Order(column + " DESC").Limit(1).Scan(&code)
	return code
}

// trailingSeq 解析编码末尾的数字
func trailingSeq(code string) int {
	i := len(code)
	for i > 0 && code[i-1] >= '0' && code[i-1] <= '9' {
		i--
	}
	if i == len(code) {
		return 0
	}
	n, _ := strconv.Atoi(code[i:])
	return n
}

// nextTemplatedCode 按「前缀模板 + 流水号长度」生成下一个编号
func nextTemplatedCode(db *gorm.DB, table, column string, companyID uint, tmpl string, seqLen int, t time.Time) string {
	prefix := renderNoTemplate(tmpl, t)
	maxCode := maxCodeWithPrefix(db, table, column, companyID, prefix)
	seq := 0
	if strings.HasPrefix(maxCode, prefix) {
		// 序号取渲染后前缀的剩余部分（前缀本身可能以数字结尾，如日期占位符）
		seq = trailingSeq(maxCode[len(prefix):])
	}
	return prefix + formatSeq(seq+1, seqLen)
}

// nextEmployeeCode 职员编号：前缀（可选加当前日期）+ 初始值/递增量
func nextEmployeeCode(db *gorm.DB, companyID uint, st numberingSettings, t time.Time) string {
	prefix := st.get("sn.employee.prefix", "")
	if st.get("sn.employee.withDate", "0") == "1" {
		prefix += t.Format("20060102")
	}
	initial := st.getInt("sn.employee.initial", 1000)
	step := st.getInt("sn.employee.step", 1)
	seqLen := st.getInt("sn.employee.seqLen", 0)
	maxCode := maxCodeWithPrefix(db, "employees", "code", companyID, prefix)
	max := initial // 初始值视为已占用，首个编号 = 初始值 + 递增量
	if strings.HasPrefix(maxCode, prefix) {
		if n := trailingSeq(maxCode[len(prefix):]); n > max {
			max = n
		}
	}
	return prefix + formatSeq(max+step, seqLen)
}

// billListOrder 单据列表默认显示顺序（bill.listDefaultOrder 设置）
func billListOrder(db *gorm.DB, companyID uint) string {
	st := loadNumberingSettings(db, companyID)
	switch st.get("bill.listDefaultOrder", "created_desc") {
	case "date_desc":
		return "bill_date DESC"
	case "no_desc":
		return "bill_no DESC"
	default:
		return "created_at DESC"
	}
}

// nextBillNo 单据编号：类型前缀 + 日期段 + 流水号，段之间用「-」连接
// prefixMode=type 时保留单据类型缩写（如 XS），none 时无前缀；
// serialGroup=day 按年月日编号、month 按年月编号、global 一直累加（无日期段）；
// timeMode=record 用录单日期，system 用系统日期。
func nextBillNo(db *gorm.DB, companyID uint, table, typePrefix string, billDate time.Time) string {
	st := loadNumberingSettings(db, companyID)
	t := billDate
	if t.IsZero() {
		t = time.Now()
	}
	if st.get("sn.bill.timeMode", "record") == "system" {
		t = time.Now()
	}
	var parts []string
	if st.get("sn.bill.prefixMode", "type") == "type" && typePrefix != "" {
		parts = append(parts, typePrefix)
	}
	switch st.get("sn.bill.serialGroup", "day") {
	case "day":
		parts = append(parts, t.Format("20060102"))
	case "month":
		parts = append(parts, t.Format("200601"))
	}
	seqLen := st.getInt("sn.bill.seqLen", 4)
	base := strings.Join(parts, "-")
	maxCode := maxCodeWithPrefix(db, table, "bill_no", companyID, base)
	seq := 0
	if maxCode == base {
		seq = 0
	} else if strings.HasPrefix(maxCode, base) {
		rest := strings.TrimPrefix(maxCode, base)
		if rest == "" || rest[0] == '-' {
			seq = trailingSeq(maxCode)
		}
	}
	if base == "" {
		return formatSeq(seq+1, seqLen)
	}
	return base + "-" + formatSeq(seq+1, seqLen)
}
