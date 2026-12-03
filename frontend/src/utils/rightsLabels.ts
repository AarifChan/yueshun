/** Labels aligned with 指掌「职员权限 / 权限组」list pages. */

export const FUNC_MODULES = [
  '单据', '销售', '资金', '库存', '仓配', '采购', 'CRM', 'BI', '营销', '商品', '资料', '生态互联', '设置', '移动端权限',
] as const

export const FIELD_RIGHTS = [
  { key: 'customerCredit', label: '客户信用额度', actions: ['查看', '编辑'] },
  { key: 'customerTerm', label: '客户账期', actions: ['查看', '编辑', '允许不开启账期'] },
  { key: 'thirdSettle', label: '第三方结算单位', actions: ['启用'] },
  { key: 'bizManager', label: '业务经理', actions: ['编辑'] },
  { key: 'allowBilling', label: '允许开单', actions: ['编辑'] },
  { key: 'levelPrice', label: '级别价', actions: ['编辑'] },
  { key: 'priceTrack', label: '价格跟踪', actions: ['编辑'] },
  { key: 'debtOrder', label: '欠款订货', actions: ['编辑'] },
  { key: 'defaultWarehouse', label: '默认发货仓库', actions: ['编辑'] },
  { key: 'settleMethod', label: '结算方式', actions: ['编辑'] },
  { key: 'customerTag', label: '客户标签', actions: ['编辑'] },
  { key: 'specialPrepay', label: '专项预收', actions: ['编辑'] },
  { key: 'receivableOpening', label: '应收期初/预收期初', actions: ['查看', '编辑'] },
  { key: 'contact', label: '联系人', actions: ['查看', '新增', '编辑', '删除'] },
] as const

export const SPECIAL_RIGHTS = ['允许查看成本', '允许查看毛利', '允许修改录单时间'] as const

export const LOCAL_APPS = ['进销存', '订货商城', 'CRM', '营销', 'BI 分析', '生态互联']

export type RoleKind = 'system' | 'admin' | 'custom'

export function roleKind(role: { code?: string; name?: string; roleType?: number }): RoleKind {
  if (role.roleType === 1) return 'system'
  if (role.roleType === 2) return 'admin'
  const code = (role.code || '').toLowerCase()
  const name = role.name || ''
  if (code === 'super_admin' || name === '系统管理员' || name === '超级管理员') return 'system'
  if (code === 'admin' || name === '管理员') return 'admin'
  return 'custom'
}

export function isProtectedStaff(row: { roleName?: string; roleType?: number }): boolean {
  const kind = roleKind({ name: row.roleName, roleType: row.roleType })
  return kind === 'system' || kind === 'admin'
}

export function customerScopeLabel(v: string): string {
  if (v === 'self' || v === 'related') return '仅与我相关客户'
  if (v === 'specified' || v === 'part' || (v && v.startsWith('specified'))) return '指定客户'
  if (v === 'dept') return '本部门'
  return '全部'
}

export function employeeScopeLabel(v: string): string {
  if (v === 'self') return '仅自己'
  if (v === 'specified' || v === 'part' || (v && v.startsWith('specified'))) return '指定职员'
  if (v === 'dept') return '本部门'
  return '全部'
}

export function warehouseScopeLabel(v: string): string {
  if (!v) return '全部'
  if (v === 'all') return '全部'
  if (v === 'none') return '无权限'
  return '指定仓库'
}

export function supplierScopeLabel(v: string): string {
  if (v === 'specified' || v === 'part' || (v && v.startsWith('specified'))) return '指定供应商'
  if (v === 'self') return '仅自己负责'
  if (v === 'none') return '无权限'
  return '全部'
}

export function productScopeLabel(v: string): string {
  if (v === 'specified' || v === 'part' || (v && v.startsWith('specified'))) return '指定商品'
  if (v === 'none') return '无权限'
  return '全部'
}

export function accountScopeLabel(v: string): string {
  if (!v || v === 'all') return '全部'
  if (v === 'none') return '无权限'
  return '指定账户'
}

export function loginTimeLabel(v: string): string {
  if (!v || v === 'all') return '全部时间'
  return v
}

export function licenseLabel(v: string): string {
  if (v === 'basic' || v === 'normal') return '基础账号'
  if (v === 'interop' || v === 'wecom') return '互通账号'
  return '-'
}

export function appsLabel(v: string): string {
  return (v || '').trim()
}

export function normalizeCustomerScope(v: string): string {
  if (v === 'self') return 'related'
  if (v === 'part') return 'specified'
  return v || 'all'
}

export function normalizeEmployeeScope(v: string): string {
  if (v === 'part') return 'specified'
  return v || 'all'
}
