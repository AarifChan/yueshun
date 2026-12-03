<template>
  <div class="employee-rights-page">
    <aside class="org-left">
      <div class="organize-header">组织架构</div>
      <el-tree
        :data="deptTree"
        node-key="id"
        default-expand-all
        highlight-current
        :current-node-key="deptId"
        :props="{ label: 'name', children: 'children' }"
        @node-click="onDeptClick"
      />
    </aside>

    <section class="org-right">
      <div class="table-search-bar">
        <el-input
          v-model="keyword"
          placeholder="请输入职员名称"
          clearable
          class="keyword"
          @keyup.enter="search"
        >
          <template #append>
            <el-button class="search-btn" @click="search">搜 索</el-button>
          </template>
        </el-input>

        <div v-if="selected.length" class="selected-handle">
          已选 <span class="num">{{ selected.length }}</span> 条
          <span class="clear-select-btn" @click="clearSelected">清空选中</span>
          <ul class="handle-list">
            <li @click="openRange(selected)"><el-icon><Edit /></el-icon><span>修改管辖范围</span></li>
            <li @click="openApps(selected)"><el-icon><Edit /></el-icon><span>修改授权应用</span></li>
            <li @click="openRole(selected)"><el-icon><Edit /></el-icon><span>修改权限组</span></li>
          </ul>
        </div>

        <div class="bar-right">
          <el-dropdown trigger="click" @command="onLicenseCmd">
            <el-button>企微许可账号 <el-icon class="el-icon--right"><ArrowDown /></el-icon></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="activate">激活许可账号</el-dropdown-item>
                <el-dropdown-item command="transfer">转移许可账号</el-dropdown-item>
                <el-dropdown-item command="records">许可账号激活记录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <span class="help-text">
            职员权限说明
            <el-popover placement="bottom-end" :width="360" trigger="hover">
              <template #reference>
                <el-icon class="help-icon"><QuestionFilled /></el-icon>
              </template>
              <div class="help-pop">
                <p>为职员授权需同时授权应用权限、权限组才可使权限生效</p>
                <p class="help-title">权限说明：</p>
                <p>职员A → 应用授权 / 权限范围 / 权限组范围</p>
                <p class="help-title">操作步骤：</p>
                <p>1、为职员A添加应用权限，使其至少可使用一种应用</p>
                <p>2、将职员A添加到权限组</p>
              </div>
            </el-popover>
          </span>
        </div>
      </div>

      <el-table
        ref="tableRef"
        :data="list"
        v-loading="loading"
        border
        height="100%"
        row-key="employeeId"
        @selection-change="onSelectionChange"
      >
        <el-table-column type="selection" width="42" align="center" :selectable="rowSelectable" />
        <el-table-column label="操作" width="58" align="center" fixed>
          <template #default="{ row }">
            <el-dropdown trigger="click" @command="(cmd: string) => onRowCmd(cmd, row)">
              <el-button link class="op-btn">
                <el-icon :size="16"><MoreFilled /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="range">修改管辖范围</el-dropdown-item>
                  <el-dropdown-item command="apps">修改授权应用</el-dropdown-item>
                  <el-dropdown-item command="role">修改权限组</el-dropdown-item>
                  <el-dropdown-item command="activate">激活许可</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="职员" width="110" fixed show-overflow-tooltip />
        <el-table-column label="已授权应用" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">{{ appsLabel(row.appScopes) }}</template>
        </el-table-column>
        <el-table-column label="权限组" width="110" show-overflow-tooltip>
          <template #default="{ row }">
            <el-button v-if="!isProtectedStaff(row)" link type="primary" @click="openRole([row])">{{ row.roleName || '-' }}</el-button>
            <span v-else>{{ row.roleName || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="客户管辖范围" width="130" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'customer')">{{ customerScopeLabel(row.customerScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="职员管辖范围" width="110" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'employee')">{{ employeeScopeLabel(row.employeeScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="仓库管辖范围" width="110" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'warehouse')">{{ warehouseScopeLabel(row.warehouseScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="供应商管辖范围" width="120" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'supplier')">{{ supplierScopeLabel(row.supplierScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="商品管辖范围" width="110" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'product')">{{ productScopeLabel(row.productScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="现金银行账户使用范围" width="160" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'account')">{{ accountScopeLabel(row.accountScope) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="允许登录时间" width="120" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="isProtectedStaff(row)" @click="openRange([row], 'login')">{{ loginTimeLabel(row.loginTimeRange) }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="许可账号类型" width="120" align="center">
          <template #default="{ row }">{{ licenseLabel(row.licenseType) }}</template>
        </el-table-column>
        <template #empty>暂无数据</template>
      </el-table>

      <div class="pager">
        <span class="pager-total">总{{ total }}条, 每页显示 {{ pageSize }}</span>
        <el-button text @click="load">刷新</el-button>
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[30, 50, 100]"
          layout="prev, pager, next, sizes, jumper"
          @current-change="load"
          @size-change="onSizeChange"
        />
      </div>
    </section>

    <!-- 修改管辖范围 -->
    <el-dialog v-model="rangeVisible" :title="rangeRows.length > 1 ? '批量修改管辖范围' : '修改管辖范围'" width="640px">
      <el-form label-width="170px">
        <el-form-item v-if="rangeFocus === 'customer' || !rangeFocus" label="客户管辖范围">
          <el-radio-group v-model="rangeForm.customerScope">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定客户</el-radio>
            <el-radio value="related">仅与我相关客户</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'employee' || !rangeFocus" label="职员管辖范围">
          <el-radio-group v-model="rangeForm.employeeScope">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定职员</el-radio>
            <el-radio value="self">仅自己</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'warehouse' || !rangeFocus" label="仓库管辖范围">
          <el-radio-group v-model="rangeForm.warehouseMode">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定仓库</el-radio>
          </el-radio-group>
          <el-select v-if="rangeForm.warehouseMode === 'specified'" v-model="rangeForm.warehouseIds" multiple filterable style="width: 100%; margin-top: 8px" placeholder="请选择仓库">
            <el-option v-for="w in warehouses" :key="w.id" :label="w.name" :value="w.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'supplier' || !rangeFocus" label="供应商管辖范围">
          <el-radio-group v-model="rangeForm.supplierScope">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定供应商</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'product' || !rangeFocus" label="商品管辖范围">
          <el-radio-group v-model="rangeForm.productScope">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定商品</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'account' || !rangeFocus" label="现金银行账户使用范围">
          <el-radio-group v-model="rangeForm.accountMode">
            <el-radio value="all">全部</el-radio>
            <el-radio value="specified">指定账户</el-radio>
            <el-radio value="none">无权限</el-radio>
          </el-radio-group>
          <el-select v-if="rangeForm.accountMode === 'specified'" v-model="rangeForm.accountIds" multiple filterable style="width: 100%; margin-top: 8px" placeholder="请选择账户">
            <el-option v-for="a in accounts" :key="a.id" :label="a.name" :value="a.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="rangeFocus === 'login' || !rangeFocus" label="允许登录时间">
          <el-radio-group v-model="rangeForm.loginMode">
            <el-radio value="all">全部时间</el-radio>
            <el-radio value="specified">指定时间</el-radio>
          </el-radio-group>
          <el-input v-if="rangeForm.loginMode === 'specified'" v-model="rangeForm.loginTimeRange" placeholder="如 08:00-22:00" style="width: 200px; margin-top: 8px" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rangeVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveRange">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="appsVisible" title="修改授权应用" width="520px">
      <el-select v-model="formAppScopes" multiple style="width: 100%" placeholder="请选择可使用应用">
        <el-option v-for="a in appOptions" :key="a" :label="a" :value="a" />
      </el-select>
      <template #footer>
        <el-button @click="appsVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveApps">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="roleVisible" :title="roleRows.length > 1 ? '批量修改权限组' : '修改权限组'" width="480px">
      <el-form label-width="90px">
        <el-form-item label="权限组" required>
          <el-select v-model="formRoleId" filterable placeholder="请选择要修改的权限组" style="width: 100%">
            <el-option v-for="r in roles" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveRole">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="activateVisible" title="激活许可账号" width="480px">
      <p class="hint">激活许可账号需对接企业微信许可，当前仅记录许可账号类型，不会向企微发起授权。</p>
      <el-form label-width="110px">
        <el-form-item label="账号类型">
          <el-radio-group v-model="activateType">
            <el-radio value="basic">基础账号</el-radio>
            <el-radio value="interop">互通账号</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="activateVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveActivate">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="transferVisible" title="转移企微许可账号" width="520px">
      <p class="hint">转移许可不会调用企业微信授权接口。转移许可的成员为在职成员且在服务商应用的可见范围内时，转移后30天后才可进行下次转移；离职或不在可见范围时不限制下次间隔。</p>
      <el-form label-width="100px">
        <el-form-item label="转移职员：" required>
          <el-select v-model="transferFrom" filterable placeholder="请输入职员姓名" style="width: 100%">
            <el-option v-for="r in list" :key="r.employeeId" :label="r.name" :value="r.employeeId" />
          </el-select>
        </el-form-item>
        <el-form-item label="接收职员：" required>
          <el-select v-model="transferTo" filterable placeholder="请选择接收职员" style="width: 100%">
            <el-option v-for="r in list" :key="'t'+r.employeeId" :label="r.name" :value="r.employeeId" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="transferVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmTransfer">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="recordsVisible" title="企微许可账号激活记录" width="760px">
      <div class="record-summary">
        <span>账号总数 基础账号：- 互通账号：-</span>
        <span>已激活账号数 -</span>
        <span>剩余可激活账号数 -</span>
      </div>
      <el-table :data="[]" border>
        <el-table-column label="激活码" min-width="140" />
        <el-table-column label="激活码状态" width="120" />
        <el-table-column label="账号类型" width="100" />
        <el-table-column label="激活时间" width="160" />
        <el-table-column label="到期时间" width="160" />
        <template #empty>暂无数据</template>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/api/client'
import {
  LOCAL_APPS,
  accountScopeLabel,
  appsLabel,
  customerScopeLabel,
  employeeScopeLabel,
  isProtectedStaff,
  licenseLabel,
  loginTimeLabel,
  productScopeLabel,
  supplierScopeLabel,
  warehouseScopeLabel,
} from '@/utils/rightsLabels'

interface Row {
  employeeId: number
  name: string
  username: string
  roleName: string
  roleId?: number
  deptId?: number
  appScopes: string
  customerScope: string
  employeeScope: string
  warehouseScope: string
  supplierScope: string
  productScope: string
  accountScope: string
  loginTimeRange: string
  licenseType: string
}
interface Option { id: number; name: string; children?: Option[] }
interface DeptNode { id: number; name: string; children?: DeptNode[] }

const list = ref<Row[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(30)
const total = ref(0)
const keyword = ref('')
const deptId = ref(0)
const deptTree = ref<DeptNode[]>([])
const companyName = ref('组织架构')

const warehouses = ref<Option[]>([])
const accounts = ref<Option[]>([])
const roles = ref<{ id: number; name: string }[]>([])
const appOptions = LOCAL_APPS

const tableRef = ref()
const selected = ref<Row[]>([])
const saving = ref(false)

const rangeVisible = ref(false)
const rangeRows = ref<Row[]>([])
const rangeFocus = ref<string>('')
const rangeForm = ref({
  customerScope: 'all',
  employeeScope: 'all',
  supplierScope: 'all',
  productScope: 'all',
  warehouseMode: 'all',
  warehouseIds: [] as number[],
  accountMode: 'all',
  accountIds: [] as number[],
  loginMode: 'all',
  loginTimeRange: '',
})

const appsVisible = ref(false)
const appRows = ref<Row[]>([])
const formAppScopes = ref<string[]>([])

const roleVisible = ref(false)
const roleRows = ref<Row[]>([])
const formRoleId = ref<number | undefined>()

const activateVisible = ref(false)
const activateRows = ref<Row[]>([])
const activateType = ref('basic')

const transferVisible = ref(false)
const transferFrom = ref<number | undefined>()
const transferTo = ref<number | undefined>()
const recordsVisible = ref(false)

function ok(res: any) {
  return res.data.code === 0 || res.data.code === 200
}

function rowSelectable(row: Row) {
  return !isProtectedStaff(row)
}

function onSelectionChange(rows: Row[]) {
  selected.value = rows
}
function clearSelected() {
  tableRef.value?.clearSelection()
  selected.value = []
}

function onDeptClick(node: DeptNode) {
  deptId.value = node.id
  page.value = 1
  load()
}

function search() {
  page.value = 1
  load()
}
function onSizeChange() {
  page.value = 1
  load()
}

async function loadDepts() {
  const [treeRes, infoRes] = await Promise.all([
    api.get('/api/v1/departments/tree'),
    api.get('/api/v1/company-info'),
  ])
  const children: DeptNode[] = ok(treeRes) ? (treeRes.data.data ?? []) : []
  if (ok(infoRes)) companyName.value = infoRes.data.data?.name || infoRes.data.data?.shortName || '组织架构'
  const root: DeptNode = { id: 0, name: companyName.value, children }
  deptTree.value = [root]
}

async function loadOptions() {
  const [w, a, r] = await Promise.all([
    api.get('/api/v1/warehouses', { params: { page: 1, pageSize: 200 } }),
    api.get('/api/v1/accounts', { params: { page: 1, pageSize: 200 } }),
    api.get('/api/v1/roles', { params: { page: 1, pageSize: 200 } }),
  ])
  if (ok(w)) warehouses.value = w.data.data?.list ?? []
  if (ok(a)) accounts.value = a.data.data?.list ?? []
  if (ok(r)) roles.value = r.data.data?.list ?? []
}

async function load() {
  loading.value = true
  try {
    const res = await api.get('/api/v1/employee-permissions', {
      params: { page: page.value, pageSize: pageSize.value, keyword: keyword.value || undefined, deptId: deptId.value || undefined },
    })
    if (!ok(res)) return
    let rows: Row[] = res.data.data?.list ?? []
    total.value = res.data.data?.total ?? rows.length

    // Until the backend restart honors deptId, filter with the employee list.
    if (deptId.value) {
      const empRes = await api.get('/api/v1/employees', { params: { page: 1, pageSize: 500, deptId: deptId.value } })
      if (ok(empRes)) {
        const ids = new Set((empRes.data.data?.list ?? []).map((e: any) => e.id))
        const filtered = rows.filter((r) => ids.has(r.employeeId) || r.deptId === deptId.value)
        if (filtered.length !== rows.length) {
          rows = filtered
          total.value = filtered.length
        }
      }
    }
    list.value = rows
  } finally {
    loading.value = false
  }
}

function onRowCmd(cmd: string, row: Row) {
  if (cmd === 'range') openRange([row])
  else if (cmd === 'apps') openApps([row])
  else if (cmd === 'role') openRole([row])
  else if (cmd === 'activate') openActivate([row])
}

function onLicenseCmd(cmd: string) {
  if (cmd === 'activate') openActivate(selected.value.length ? selected.value : [])
  else if (cmd === 'transfer') {
    transferFrom.value = selected.value[0]?.employeeId
    transferTo.value = undefined
    transferVisible.value = true
  } else if (cmd === 'records') recordsVisible.value = true
}

function warnProtected(rows: Row[]) {
  if (rows.some(isProtectedStaff)) {
    ElMessage.warning('选择的用户中包含“超级管理员”或“管理员”用户!')
    return true
  }
  return false
}

function openRange(rows: Row[], focus = '') {
  if (!rows.length || warnProtected(rows)) return
  rangeRows.value = rows
  rangeFocus.value = focus
  const row = rows[0]
  const wh = row.warehouseScope && row.warehouseScope !== 'all' && row.warehouseScope !== 'none'
  const ac = row.accountScope && row.accountScope !== 'all' && row.accountScope !== 'none'
  rangeForm.value = {
    customerScope: row.customerScope === 'self' ? 'related' : (row.customerScope || 'all'),
    employeeScope: row.employeeScope || 'all',
    supplierScope: row.supplierScope || 'all',
    productScope: row.productScope || 'all',
    warehouseMode: wh ? 'specified' : (row.warehouseScope === 'none' ? 'none' : 'all'),
    warehouseIds: wh ? row.warehouseScope.split(',').filter(Boolean).map(Number) : [],
    accountMode: row.accountScope === 'none' ? 'none' : (ac ? 'specified' : 'all'),
    accountIds: ac ? row.accountScope.split(',').filter(Boolean).map(Number) : [],
    loginMode: row.loginTimeRange ? 'specified' : 'all',
    loginTimeRange: row.loginTimeRange || '',
  }
  rangeVisible.value = true
}

function openApps(rows: Row[]) {
  if (!rows.length || warnProtected(rows)) return
  appRows.value = rows
  formAppScopes.value = rows[0].appScopes ? rows[0].appScopes.split(',').filter(Boolean) : []
  appsVisible.value = true
}

function openRole(rows: Row[]) {
  if (!rows.length || warnProtected(rows)) return
  roleRows.value = rows
  formRoleId.value = rows[0].roleId
  roleVisible.value = true
}

function openActivate(rows: Row[]) {
  activateRows.value = rows
  activateType.value = rows[0]?.licenseType === 'interop' || rows[0]?.licenseType === 'wecom' ? 'interop' : 'basic'
  activateVisible.value = true
}

async function saveRows(rows: Row[], payload: Record<string, unknown>, alsoRoleId?: number) {
  for (const row of rows) {
    const body = {
      appScopes: row.appScopes,
      customerScope: row.customerScope,
      employeeScope: row.employeeScope,
      warehouseScope: row.warehouseScope,
      supplierScope: row.supplierScope,
      productScope: row.productScope,
      accountScope: row.accountScope,
      loginTimeRange: row.loginTimeRange,
      licenseType: row.licenseType,
      ...payload,
    }
    const res = await api.put(`/api/v1/employee-permissions/${row.employeeId}`, body)
    if (!ok(res)) throw new Error(res.data.message || '保存失败')
    if (alsoRoleId) {
      const empRes = await api.get('/api/v1/employees', { params: { page: 1, pageSize: 500 } })
      const emp = ok(empRes) ? (empRes.data.data?.list ?? []).find((e: any) => e.id === row.employeeId) : null
      if (!emp) throw new Error('未找到职员档案，无法修改权限组')
      const put = await api.put(`/api/v1/employees/${row.employeeId}`, {
        deptId: emp.deptId,
        roleId: alsoRoleId,
        name: emp.name,
        phone: emp.phone || '',
        email: emp.email || '',
        status: emp.status,
      })
      if (!ok(put)) throw new Error(put.data.message || '修改权限组失败')
    }
  }
}

async function saveRange() {
  saving.value = true
  try {
    const f = rangeForm.value
    const payload: Record<string, unknown> = {
      customerScope: f.customerScope,
      employeeScope: f.employeeScope,
      supplierScope: f.supplierScope,
      productScope: f.productScope,
      warehouseScope: f.warehouseMode === 'specified' ? f.warehouseIds.join(',') : (f.warehouseMode === 'none' ? 'none' : ''),
      accountScope: f.accountMode === 'specified' ? f.accountIds.join(',') : (f.accountMode === 'none' ? 'none' : ''),
      loginTimeRange: f.loginMode === 'specified' ? f.loginTimeRange : '',
    }
    await saveRows(rangeRows.value, payload)
    ElMessage.success('修改成功')
    rangeVisible.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e.message || '保存失败')
  } finally { saving.value = false }
}

async function saveApps() {
  saving.value = true
  try {
    await saveRows(appRows.value, { appScopes: formAppScopes.value.join(',') })
    ElMessage.success('修改成功')
    appsVisible.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e.message || '保存失败')
  } finally { saving.value = false }
}

async function saveRole() {
  if (!formRoleId.value) { ElMessage.warning('请选择要修改的权限组'); return }
  saving.value = true
  try {
    await saveRows(roleRows.value, {}, formRoleId.value)
    ElMessage.success('修改权限组成功')
    roleVisible.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e.message || '保存失败')
  } finally { saving.value = false }
}

async function saveActivate() {
  if (!activateRows.value.length) { activateVisible.value = false; return }
  saving.value = true
  try {
    await saveRows(activateRows.value, { licenseType: activateType.value })
    ElMessage.success('已保存许可账号类型')
    activateVisible.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e.message || '保存失败')
  } finally { saving.value = false }
}

function confirmTransfer() {
  if (!transferFrom.value) { ElMessage.warning('请选择转移职员！'); return }
  if (!transferTo.value) { ElMessage.warning('请选择接收职员'); return }
  ElMessage.info('未对接企业微信许可转移，未执行实际转移')
  transferVisible.value = false
}

onMounted(() => {
  loadDepts()
  loadOptions()
  load()
})
</script>

<style scoped>
.employee-rights-page {
  display: flex;
  min-height: 0;
  flex: 1;
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  overflow: hidden;
}
.org-left {
  width: 220px;
  flex-shrink: 0;
  border-right: 1px solid #ebeef5;
  padding: 8px;
  overflow: auto;
}
.organize-header { font-weight: 600; padding: 8px 8px 12px; }
.org-right {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  padding: 8px 12px 0;
}
.table-search-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.keyword { width: 260px; }
.bar-right { margin-left: auto; display: flex; align-items: center; gap: 12px; }
.help-text { display: inline-flex; align-items: center; gap: 4px; color: #303133; font-size: 13px; cursor: default; }
.help-icon { color: #909399; }
.help-pop p { margin: 0 0 8px; font-size: 13px; line-height: 1.6; }
.help-title { font-weight: 600; margin-top: 8px !important; }
.selected-handle {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  flex-wrap: wrap;
}
.selected-handle .num, .clear-select-btn { color: #1447ff; cursor: pointer; }
.handle-list { display: flex; list-style: none; margin: 0; padding: 0; gap: 12px; }
.handle-list li { display: flex; align-items: center; gap: 4px; color: #1447ff; cursor: pointer; }
.op-btn { padding: 0 4px; }
.pager {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0 12px;
  flex-wrap: wrap;
}
.pager-total { color: #646a73; font-size: 13px; }
.pager :deep(.el-pagination) { margin-left: auto; }
.hint { color: #646a73; font-size: 13px; line-height: 1.6; margin: 0 0 12px; }
.record-summary { display: flex; gap: 24px; margin-bottom: 12px; font-size: 13px; color: #303133; }
</style>
