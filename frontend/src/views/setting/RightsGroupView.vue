<template>
  <div class="rights-group-page" v-loading="loading">
    <aside class="org-left">
      <div class="organize-header">
        <span class="header-icon">权限组</span>
        <el-button class="add-btn" type="primary" link @click="openAdd">+添加权限组</el-button>
      </div>
      <ul class="group-nav">
        <li
          v-for="g in groups"
          :key="g.id"
          class="nav-item"
          :class="{ active: current?.id === g.id }"
          :title="g.name"
          @click="selectGroup(g)"
        >
          {{ g.name }} ({{ g.memberCount ?? 0 }})
        </li>
        <li v-if="!groups.length" class="nav-empty">暂无数据</li>
      </ul>
    </aside>

    <section class="org-right" v-if="current">
      <!-- 系统管理员 / 管理员：只读说明 + 职员列表 -->
      <template v-if="kind !== 'custom'">
        <div class="info-rows">
          <div class="info-row">
            <div class="info-label">权限组名称</div>
            <div class="info-value">{{ current.name }}</div>
          </div>
          <div class="info-row">
            <div class="info-label">操作权限</div>
            <div class="info-value">{{ builtinOpText }}</div>
          </div>
          <div class="info-row">
            <div class="info-label">权限组职员</div>
            <div class="info-value member-list">
              <span v-for="m in members" :key="m.id" class="member-tag">{{ m.name }}</span>
              <span v-if="!members.length" class="muted">暂无职员</span>
            </div>
          </div>
        </div>
      </template>

      <!-- 自定义权限组 -->
      <template v-else>
        <div class="other-header">
          <span class="group-name-title">权限组名称</span>
          <template v-if="!editing">
            <span class="group-name">{{ current.name }}</span>
            <div class="meta">
              <span class="creator-text">创建人： {{ current.creatorName || '系统创建' }}</span>
              <span class="modifier-text">最后修改人： {{ current.updaterName || '-' }}</span>
            </div>
            <div class="header-actions">
              <el-button type="primary" link @click="copyGroup">复制新增</el-button>
              <el-button type="primary" link @click="startEdit">编辑</el-button>
            </div>
          </template>
          <template v-else>
            <el-input v-model="form.name" maxlength="20" placeholder="请输入" style="width: 220px" />
            <div v-if="nameError" class="err-msg">请输入权限组名称</div>
            <div class="header-actions">
              <el-button type="danger" link @click="removeGroup">删除</el-button>
              <el-button @click="cancelEdit">取消</el-button>
              <el-button type="primary" :loading="saving" @click="saveGroup">保存</el-button>
            </div>
          </template>
        </div>

        <div class="other-center" :class="{ disabled: !editing }">
          <div class="block">
            <div class="block-header">数据权限</div>
            <el-tabs v-model="dataTab">
              <el-tab-pane label="客户数据" name="customer">
                <el-radio-group v-model="form.dataRights.customerMode" :disabled="!editing" class="col-radios">
                  <el-radio value="all">全部客户</el-radio>
                  <el-radio value="partial">部分客户(可查看满足以下任一字段条件的客户)</el-radio>
                </el-radio-group>
                <div v-if="form.dataRights.customerMode === 'partial'" class="partial-box">
                  <el-checkbox v-model="form.dataRights.selfBuilt" :disabled="!editing">自建客户</el-checkbox>
                  <el-checkbox v-model="form.dataRights.ownManager" :disabled="!editing">业务经理归属为自己的客户</el-checkbox>
                  <el-checkbox v-model="form.dataRights.byAttr" :disabled="!editing">按客户属性设置范围</el-checkbox>
                  <el-checkbox v-model="form.dataRights.byDept" :disabled="!editing">按部门和职员设置范围</el-checkbox>
                  <div v-if="form.dataRights.byDept" class="hint">职员/部门</div>
                </div>
              </el-tab-pane>
              <el-tab-pane label="他人汇报数据" name="report">
                <el-radio-group v-model="form.dataRights.reportMode" :disabled="!editing" class="col-radios">
                  <el-radio value="all">全部职员汇报</el-radio>
                  <el-radio value="partial">部分职员汇报</el-radio>
                  <el-radio value="manager">部门管理人或指数上级管辖范围内职员汇报</el-radio>
                  <el-radio value="dept">按部门和职员设置范围</el-radio>
                </el-radio-group>
                <div v-if="form.dataRights.reportMode === 'dept'" class="hint">职员/部门</div>
              </el-tab-pane>
            </el-tabs>
          </div>

          <div class="block">
            <div class="block-header">功能权限</div>
            <div class="func-layout">
              <ul class="func-nav">
                <li
                  v-for="m in funcModules"
                  :key="m"
                  :class="{ active: funcModule === m }"
                  @click="funcModule = m"
                >{{ m }}</li>
              </ul>
              <div class="func-body">
                <el-checkbox v-model="form.funcRights[funcModule].view" :disabled="!editing">查看</el-checkbox>
                <el-checkbox v-model="form.funcRights[funcModule].export" :disabled="!editing">导出</el-checkbox>
              </div>
            </div>
          </div>

          <div class="block">
            <div class="block-header">字段权限</div>
            <div class="func-layout">
              <ul class="func-nav">
                <li :class="{ active: fieldTab === 'customer' }" @click="fieldTab = 'customer'">客户字段</li>
                <li :class="{ active: fieldTab === 'supplier' }" @click="fieldTab = 'supplier'">供应商字段</li>
              </ul>
              <div class="func-body field-body" v-if="fieldTab === 'customer'">
                <div v-for="item in fieldRights" :key="item.key" class="field-row">
                  <span class="field-label">{{ item.label }}</span>
                  <el-checkbox
                    v-for="act in item.actions"
                    :key="act"
                    :model-value="!!form.fieldRights[item.key]?.includes(act)"
                    :disabled="!editing"
                    @change="(v: boolean) => toggleField(item.key, act, v)"
                  >{{ act }}</el-checkbox>
                </div>
              </div>
              <div class="func-body" v-else>
                <span class="muted">供应商字段权限以编辑态保存的勾选为准；本次对照页未展开更多项。</span>
              </div>
            </div>
          </div>

          <div class="block">
            <div class="block-header">特殊权限</div>
            <div class="special-list">
              <el-checkbox
                v-for="s in specialRights"
                :key="s"
                :model-value="form.specialRights.includes(s)"
                :disabled="!editing"
                @change="(v: boolean) => toggleSpecial(s, v)"
              >{{ s }}</el-checkbox>
            </div>
          </div>

          <div class="block">
            <div class="block-header">权限组职员</div>
            <div class="member-list">
              <span v-for="m in members" :key="m.id" class="member-tag">{{ m.name }}</span>
              <span v-if="!members.length" class="muted">暂无职员</span>
            </div>
          </div>
        </div>
      </template>
    </section>
    <section v-else class="org-right empty">暂无数据</section>

    <el-dialog v-model="addVisible" title="添加权限组" width="480px" :close-on-click-modal="false">
      <el-form label-width="100px">
        <el-form-item label="权限组名称" required>
          <el-input v-model="addName" maxlength="20" placeholder="请输入权限组名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="createGroup">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api/client'
import { FIELD_RIGHTS, FUNC_MODULES, SPECIAL_RIGHTS, roleKind, type RoleKind } from '@/utils/rightsLabels'

interface RoleRow {
  id: number
  name: string
  code: string
  description?: string
  status?: number
  memberCount?: number
  roleType?: number
  creatorName?: string
  updaterName?: string
  config?: RightsConfig
}
interface Member { id: number; name: string }
interface RightsConfig {
  dataRights: {
    customerMode: 'all' | 'partial'
    selfBuilt: boolean
    ownManager: boolean
    byAttr: boolean
    byDept: boolean
    reportMode: 'all' | 'partial' | 'manager' | 'dept'
  }
  funcRights: Record<string, { view: boolean; export: boolean }>
  fieldRights: Record<string, string[]>
  specialRights: string[]
}

const funcModules = FUNC_MODULES
const fieldRights = FIELD_RIGHTS
const specialRights = [...SPECIAL_RIGHTS]

function emptyConfig(): RightsConfig {
  const funcRights: RightsConfig['funcRights'] = {}
  for (const m of FUNC_MODULES) funcRights[m] = { view: true, export: false }
  return {
    dataRights: {
      customerMode: 'all', selfBuilt: false, ownManager: false, byAttr: false, byDept: false, reportMode: 'all',
    },
    funcRights,
    fieldRights: {},
    specialRights: [],
  }
}

function parseConfig(row: RoleRow): RightsConfig {
  const base = emptyConfig()
  let raw = row.config as RightsConfig | string | undefined
  if (typeof raw === 'string' && raw.trim()) {
    try { raw = JSON.parse(raw) } catch { raw = undefined }
  }
  if (raw && typeof raw === 'object') {
    return {
      ...base,
      ...raw,
      dataRights: { ...base.dataRights, ...(raw.dataRights || {}) },
      funcRights: { ...base.funcRights, ...(raw.funcRights || {}) },
      fieldRights: { ...(raw.fieldRights || {}) },
      specialRights: raw.specialRights || [],
    }
  }
  if (row.description) {
    try {
      const parsed = JSON.parse(row.description)
      if (parsed && parsed.dataRights) return parseConfig({ ...row, config: parsed, description: '' })
    } catch { /* plain description */ }
  }
  return base
}

const loading = ref(false)
const saving = ref(false)
const groups = ref<RoleRow[]>([])
const current = ref<RoleRow | null>(null)
const members = ref<Member[]>([])
const editing = ref(false)
const addVisible = ref(false)
const addName = ref('')
const nameError = ref(false)
const dataTab = ref('customer')
const funcModule = ref<string>('单据')
const fieldTab = ref<'customer' | 'supplier'>('customer')
const form = reactive({
  name: '',
  ...emptyConfig(),
})

const kind = computed<RoleKind>(() => (current.value ? roleKind(current.value) : 'custom'))
const builtinOpText = computed(() =>
  kind.value === 'system' ? '可操作所有功能' : '可操作所有功能，不可影响系统管理员',
)

function ok(res: any) {
  return res.data.code === 0 || res.data.code === 200
}

async function loadGroups() {
  loading.value = true
  try {
    const res = await api.get('/api/v1/roles', { params: { page: 1, pageSize: 200 } })
    if (!ok(res)) return
    const list: RoleRow[] = res.data.data?.list ?? res.data.data ?? []
    const empRes = await api.get('/api/v1/employees', { params: { page: 1, pageSize: 500 } })
    const emps: { id: number; name: string; roleId: number }[] = ok(empRes) ? (empRes.data.data?.list ?? []) : []
    const counts: Record<number, number> = {}
    for (const e of emps) counts[e.roleId] = (counts[e.roleId] || 0) + 1
    groups.value = list.map((g) => ({
      ...g,
      memberCount: g.memberCount ?? counts[g.id] ?? 0,
    }))
    if (!current.value && groups.value.length) await selectGroup(groups.value[0])
    else if (current.value) {
      const next = groups.value.find((g) => g.id === current.value!.id)
      if (next) current.value = next
    }
  } finally {
    loading.value = false
  }
}

async function loadMembers(roleId: number) {
  const res = await api.get('/api/v1/employees', { params: { page: 1, pageSize: 500, roleId } })
  members.value = ok(res) ? (res.data.data?.list ?? []).map((e: any) => ({ id: e.id, name: e.name })) : []
}

async function selectGroup(g: RoleRow) {
  if (editing.value) {
    try {
      await ElMessageBox.confirm('正在编辑，切换权限组将放弃未保存的修改，是否继续？', '提示', { type: 'warning' })
    } catch { return }
    editing.value = false
  }
  current.value = g
  applyForm(g)
  await loadMembers(g.id)
}

function applyForm(g: RoleRow) {
  const cfg = parseConfig(g)
  form.name = g.name
  form.dataRights = cfg.dataRights
  form.funcRights = cfg.funcRights
  form.fieldRights = cfg.fieldRights
  form.specialRights = cfg.specialRights
  nameError.value = false
  dataTab.value = 'customer'
  funcModule.value = '单据'
  fieldTab.value = 'customer'
}

function startEdit() { editing.value = true }
function cancelEdit() {
  if (current.value) applyForm(current.value)
  editing.value = false
}

function toggleField(key: string, act: string, on: boolean) {
  const cur = form.fieldRights[key] ? [...form.fieldRights[key]] : []
  const i = cur.indexOf(act)
  if (on && i < 0) cur.push(act)
  if (!on && i >= 0) cur.splice(i, 1)
  form.fieldRights[key] = cur
}
function toggleSpecial(s: string, on: boolean) {
  const i = form.specialRights.indexOf(s)
  if (on && i < 0) form.specialRights.push(s)
  if (!on && i >= 0) form.specialRights.splice(i, 1)
}

function payloadConfig(): RightsConfig {
  return {
    dataRights: { ...form.dataRights },
    funcRights: { ...form.funcRights },
    fieldRights: { ...form.fieldRights },
    specialRights: [...form.specialRights],
  }
}

async function saveGroup() {
  if (!current.value) return
  if (!form.name.trim()) { nameError.value = true; return }
  nameError.value = false
  saving.value = true
  try {
    const cfg = payloadConfig()
    const res = await api.put(`/api/v1/roles/${current.value.id}`, {
      name: form.name.trim(),
      code: current.value.code,
      status: current.value.status ?? 1,
      description: current.value.description,
      config: cfg,
    })
    if (ok(res)) {
      ElMessage.success('修改成功')
      editing.value = false
      await loadGroups()
    } else ElMessage.error(res.data.message || '保存失败')
  } finally { saving.value = false }
}

function openAdd() {
  addName.value = ''
  addVisible.value = true
}

async function createGroup() {
  const name = addName.value.trim()
  if (!name) { ElMessage.warning('请输入权限组名称'); return }
  saving.value = true
  try {
    const code = `group_${Date.now()}`
    const res = await api.post('/api/v1/roles', {
      name, code, status: 1, description: '', config: emptyConfig(),
    })
    if (ok(res)) {
      ElMessage.success('添加成功')
      addVisible.value = false
      await loadGroups()
      const created = res.data.data
      if (created?.id) {
        const g = groups.value.find((x) => x.id === created.id)
        if (g) await selectGroup(g)
      }
    } else ElMessage.error(res.data.message || '添加失败')
  } finally { saving.value = false }
}

async function copyGroup() {
  if (!current.value) return
  saving.value = true
  try {
    const res = await api.post('/api/v1/roles', {
      name: `${current.value.name}复制`,
      code: `group_${Date.now()}`,
      status: 1,
      description: current.value.description || '',
      config: parseConfig(current.value),
    })
    if (ok(res)) {
      ElMessage.success('添加成功')
      await loadGroups()
    } else ElMessage.error(res.data.message || '复制失败')
  } finally { saving.value = false }
}

async function removeGroup() {
  if (!current.value) return
  try {
    await ElMessageBox.confirm('确定删除该权限组？删除后权限组职员恢复为无权限', '提示', { type: 'warning' })
  } catch { return }
  try {
    const res = await api.delete(`/api/v1/roles/${current.value.id}`)
    if (ok(res)) {
      ElMessage.success('删除成功')
      editing.value = false
      current.value = null
      await loadGroups()
    } else ElMessage.error(res.data.message || '删除失败')
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || '删除失败')
  }
}

onMounted(loadGroups)
</script>

<style scoped>
.rights-group-page {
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
  display: flex;
  flex-direction: column;
}
.organize-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 12px 8px;
}
.header-icon { font-weight: 600; color: #1f2329; }
.add-btn { padding: 0; }
.group-nav { list-style: none; margin: 0; padding: 0 8px 12px; overflow: auto; flex: 1; }
.nav-item {
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  color: #303133;
  margin-bottom: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.nav-item:hover { background: #f5f7fa; }
.nav-item.active { background: #eef1fe; color: #1447ff; font-weight: 600; }
.nav-empty, .empty, .muted { color: #909399; font-size: 13px; padding: 16px; }
.org-right { flex: 1; min-width: 0; padding: 16px 20px; overflow: auto; }
.info-rows { display: flex; flex-direction: column; gap: 16px; }
.info-row { display: flex; gap: 24px; }
.info-label { width: 96px; flex-shrink: 0; color: #646a73; }
.info-value { color: #1f2329; }
.other-header { display: flex; align-items: center; flex-wrap: wrap; gap: 10px 16px; margin-bottom: 16px; }
.group-name-title { color: #646a73; }
.group-name { font-weight: 600; font-size: 16px; }
.meta { display: flex; gap: 16px; color: #909399; font-size: 13px; margin-left: auto; }
.header-actions { display: flex; gap: 4px; }
.err-msg { color: #f56c6c; font-size: 12px; width: 100%; }
.other-center.disabled { opacity: 1; }
.block { margin-bottom: 20px; }
.block-header {
  font-weight: 600;
  margin-bottom: 10px;
  padding-left: 8px;
  border-left: 3px solid #1447ff;
}
.col-radios { display: flex; flex-direction: column; align-items: flex-start; gap: 8px; }
.partial-box { display: flex; flex-direction: column; gap: 6px; margin: 8px 0 0 22px; }
.hint { color: #909399; font-size: 12px; margin-top: 4px; }
.func-layout { display: flex; border: 1px solid #ebeef5; border-radius: 6px; min-height: 180px; }
.func-nav {
  width: 140px;
  margin: 0;
  padding: 8px 0;
  list-style: none;
  border-right: 1px solid #ebeef5;
  overflow: auto;
}
.func-nav li { padding: 7px 14px; cursor: pointer; font-size: 13px; }
.func-nav li.active { color: #1447ff; background: #f0f3ff; font-weight: 600; }
.func-body { padding: 16px; display: flex; flex-wrap: wrap; gap: 8px 16px; align-content: flex-start; }
.field-body { flex-direction: column; width: 100%; }
.field-row { display: flex; align-items: center; gap: 12px; }
.field-label { width: 150px; flex-shrink: 0; color: #303133; }
.special-list { display: flex; flex-direction: column; gap: 8px; padding-left: 4px; }
.member-list { display: flex; flex-wrap: wrap; gap: 8px; }
.member-tag { background: #f5f7fa; border-radius: 4px; padding: 2px 8px; font-size: 13px; }
</style>
