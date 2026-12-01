<template>
  <div v-loading="loading" class="numbering-settings">
    <div v-for="row in rows" :key="row.title" class="rule-row">
      <span class="rule-label">{{ row.title }}</span>
      <span class="rule-actions">
        <el-button link type="primary" class="set-link" @click="openDialog(row)">设置</el-button>
        <el-switch
          v-if="row.switchKey"
          :model-value="st[row.switchKey] === '1'"
          @change="(v: boolean) => (st[row.switchKey!] = v ? '1' : '0')"
        />
      </span>
    </div>

    <el-button type="primary" :loading="saving" style="margin-top: 8px" @click="save">保存</el-button>

    <el-dialog v-model="dialogVisible" :title="activeRow?.dialogTitle" width="560px" append-to-body>
      <!-- 前缀模板规则：商品 / 客户 / 供应商 / 审批 -->
      <template v-if="activeRow?.dialog === 'prefix'">
        <el-form label-width="110px">
          <el-form-item required>
            <template #label>
              编号前缀
              <el-tooltip placement="top">
                <template #content>
                  支持占位符：{{ '{y}' }} 四位年份、{{ '{y2}' }} 两位年份、<br />
                  {{ '{m2}' }} 两位月份、{{ '{d2}' }} 两位日期
                </template>
                <el-icon class="help-icon"><QuestionFilled /></el-icon>
              </el-tooltip>
              ：
            </template>
            <el-input v-model="draft.prefix" maxlength="40" placeholder="如 SP{y2}{m2}" />
          </el-form-item>
          <el-form-item label="流水号长度：" required>
            <el-input-number v-model="draft.seqLen" :min="0" :max="10" />
          </el-form-item>
          <el-form-item label="预览：">
            <span class="preview-text">{{ prefixPreview }}</span>
          </el-form-item>
        </el-form>
      </template>

      <!-- 职员编号规则 -->
      <template v-else-if="activeRow?.dialog === 'employee'">
        <el-alert type="info" :closable="false" show-icon title="编号更改后，老员工编号不受影响，新员工编号将按新的规则生成" style="margin-bottom: 16px" />
        <el-form label-width="110px">
          <el-form-item label="员工编号：" required>
            <el-input v-model="draft.prefix" maxlength="40" placeholder="编号前缀，可留空" />
          </el-form-item>
          <el-form-item label=" ">
            <el-checkbox v-model="draft.withDate" label="编号前缀后面加上当前日期" />
          </el-form-item>
          <el-form-item label="编号初始值：" required>
            <el-input-number v-model="draft.initial" :min="0" :max="99999999" />
          </el-form-item>
          <el-form-item label="自动递增量：" required>
            <el-input-number v-model="draft.step" :min="1" :max="9999" />
          </el-form-item>
          <el-form-item label="流水号长度：" required>
            <el-input-number v-model="draft.seqLen" :min="0" :max="10" />
          </el-form-item>
          <el-form-item label="预览：">
            <span class="preview-text">{{ employeePreview }}</span>
          </el-form-item>
        </el-form>
      </template>

      <!-- 单据编号规则 -->
      <template v-else-if="activeRow?.dialog === 'bill'">
        <el-alert type="info" :closable="false" show-icon title="单据编号规则更改后，新开单据将按新规则生成" style="margin-bottom: 16px" />
        <el-form label-width="130px">
          <el-form-item label="单据编号前缀：">
            <el-select v-model="draft.prefixMode" style="width: 100%">
              <el-option label="单据类型缩写（如 XS）" value="type" />
              <el-option label="无" value="none" />
            </el-select>
          </el-form-item>
          <el-form-item label="单据编号中时间：">
            <el-select v-model="draft.timeMode" style="width: 100%">
              <el-option label="以录单日期生成" value="record" />
              <el-option label="以系统日期生成" value="system" />
            </el-select>
          </el-form-item>
          <el-form-item label="单据编号流水：">
            <el-select v-model="draft.serialGroup" style="width: 100%">
              <el-option label="按年月日编号" value="day" />
              <el-option label="按年月编号" value="month" />
              <el-option label="一直累加" value="global" />
            </el-select>
          </el-form-item>
          <el-form-item label="流水号长度：">
            <el-select v-model="draft.seqLen" style="width: 100%">
              <el-option :label="`${n}位`" :value="n" v-for="n in [3, 4, 5, 6]" :key="n" />
            </el-select>
          </el-form-item>
          <el-form-item label=" ">
            <span class="hint">流水号长度仅支持由小调整到大</span>
          </el-form-item>
          <el-form-item label="预览：">
            <span class="preview-text">{{ billPreview }}</span>
          </el-form-item>
        </el-form>
      </template>

      <template #footer>
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="confirmDialog">确 定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '@/api/client'

interface RuleRow {
  title: string
  /** 前缀模板规则对应的设置键前缀，如 sn.customer */
  keyBase?: string
  switchKey?: string
  dialog: 'prefix' | 'employee' | 'bill'
  dialogTitle: string
}

// 与后端 numbering.go 默认值保持一致
const DEFAULTS: Record<string, string> = {
  'sn.product.auto': '1', 'sn.product.prefix': 'SP{y2}{m2}', 'sn.product.seqLen': '6',
  'sn.customer.auto': '1', 'sn.customer.prefix': 'KH{y}{m2}{d2}', 'sn.customer.seqLen': '6',
  'sn.supplier.auto': '1', 'sn.supplier.prefix': 'GYS{y}{m2}{d2}', 'sn.supplier.seqLen': '6',
  'sn.employee.auto': '1', 'sn.employee.prefix': '', 'sn.employee.withDate': '0',
  'sn.employee.initial': '1000', 'sn.employee.step': '1', 'sn.employee.seqLen': '0',
  'sn.bill.prefixMode': 'type', 'sn.bill.timeMode': 'record', 'sn.bill.serialGroup': 'day', 'sn.bill.seqLen': '4',
  'sn.approval.auto': '1', 'sn.approval.prefix': 'SP{y}{m2}{d2}', 'sn.approval.seqLen': '6',
}

const st = reactive<Record<string, string>>({ ...DEFAULTS })
const loading = ref(false)
const saving = ref(false)

function now() {
  const d = new Date()
  return {
    y: String(d.getFullYear()),
    y2: String(d.getFullYear()).slice(2),
    m2: String(d.getMonth() + 1).padStart(2, '0'),
    d2: String(d.getDate()).padStart(2, '0'),
  }
}

function renderTmpl(tmpl: string) {
  const t = now()
  return (tmpl || '')
    .replace(/\{y2\}/g, t.y2)
    .replace(/\{y\}/g, t.y)
    .replace(/\{m2\}/g, t.m2)
    .replace(/\{d2\}/g, t.d2)
}

function padSeq(n: number, width: number) {
  const s = String(n)
  return width > 0 ? s.padStart(width, '0') : s
}

const num = (key: string, def: number) => {
  const v = parseInt(st[key] ?? '', 10)
  return Number.isNaN(v) ? def : v
}

const rows: RuleRow[] = [
  { title: '商品自动编号设置', keyBase: 'sn.product', switchKey: 'sn.product.auto', dialog: 'prefix', dialogTitle: '商品自动编号规则设置' },
  { title: '客户自动编号设置', keyBase: 'sn.customer', dialog: 'prefix', dialogTitle: '客户自动编号规则设置' },
  { title: '供应商自动编号设置', keyBase: 'sn.supplier', dialog: 'prefix', dialogTitle: '供应商自动编号规则设置' },
  { title: '职员自动编号设置', dialog: 'employee', dialogTitle: '职员自动编号规则设置' },
  { title: '单据编号生成规则设置', dialog: 'bill', dialogTitle: '单据编号生成规则设置' },
  { title: '审批自动编号设置', keyBase: 'sn.approval', dialog: 'prefix', dialogTitle: '审批自动编号规则设置' },
]

function employeePreviewFrom(s: Record<string, string>) {
  const t = now()
  const prefix = (s['sn.employee.prefix'] || '') + (s['sn.employee.withDate'] === '1' ? `${t.y}${t.m2}${t.d2}` : '')
  const initial = parseInt(s['sn.employee.initial'] || '1000', 10) || 0
  const step = parseInt(s['sn.employee.step'] || '1', 10) || 1
  const seqLen = parseInt(s['sn.employee.seqLen'] || '0', 10) || 0
  return prefix + padSeq(initial + step, seqLen)
}

function billPreviewFrom(s: Record<string, string>) {
  const t = now()
  const parts: string[] = []
  if ((s['sn.bill.prefixMode'] || 'type') === 'type') parts.push('XS')
  const group = s['sn.bill.serialGroup'] || 'day'
  if (group === 'day') parts.push(`${t.y}${t.m2}${t.d2}`)
  else if (group === 'month') parts.push(`${t.y}${t.m2}`)
  const base = parts.join('-')
  const seq = padSeq(1, parseInt(s['sn.bill.seqLen'] || '4', 10) || 4)
  return base ? `${base}-${seq}` : seq
}

// ---- 弹窗 ----
const dialogVisible = ref(false)
const activeRow = ref<RuleRow | null>(null)
const draft = reactive({
  prefix: '', seqLen: 6, withDate: false, initial: 1000, step: 1,
  prefixMode: 'type', timeMode: 'record', serialGroup: 'day',
})

const prefixPreview = computed(() => renderTmpl(draft.prefix) + padSeq(1, draft.seqLen))
const employeePreview = computed(() => employeePreviewFrom({
  'sn.employee.prefix': draft.prefix,
  'sn.employee.withDate': draft.withDate ? '1' : '0',
  'sn.employee.initial': String(draft.initial),
  'sn.employee.step': String(draft.step),
  'sn.employee.seqLen': String(draft.seqLen),
}))
const billPreview = computed(() => billPreviewFrom({
  'sn.bill.prefixMode': draft.prefixMode,
  'sn.bill.timeMode': draft.timeMode,
  'sn.bill.serialGroup': draft.serialGroup,
  'sn.bill.seqLen': String(draft.seqLen),
}))

function openDialog(row: RuleRow) {
  activeRow.value = row
  if (row.dialog === 'prefix') {
    draft.prefix = st[`${row.keyBase}.prefix`] || ''
    draft.seqLen = num(`${row.keyBase}.seqLen`, 6)
  } else if (row.dialog === 'employee') {
    draft.prefix = st['sn.employee.prefix'] || ''
    draft.withDate = st['sn.employee.withDate'] === '1'
    draft.initial = num('sn.employee.initial', 1000)
    draft.step = num('sn.employee.step', 1)
    draft.seqLen = num('sn.employee.seqLen', 0)
  } else {
    draft.prefixMode = st['sn.bill.prefixMode'] || 'type'
    draft.timeMode = st['sn.bill.timeMode'] || 'record'
    draft.serialGroup = st['sn.bill.serialGroup'] || 'day'
    draft.seqLen = num('sn.bill.seqLen', 4)
  }
  dialogVisible.value = true
}

function confirmDialog() {
  const row = activeRow.value
  if (!row) return
  if (row.dialog === 'prefix') {
    if (!draft.prefix.trim()) {
      ElMessage.warning('请填写编号前缀')
      return
    }
    st[`${row.keyBase}.prefix`] = draft.prefix.trim()
    st[`${row.keyBase}.seqLen`] = String(draft.seqLen)
  } else if (row.dialog === 'employee') {
    st['sn.employee.prefix'] = draft.prefix.trim()
    st['sn.employee.withDate'] = draft.withDate ? '1' : '0'
    st['sn.employee.initial'] = String(draft.initial)
    st['sn.employee.step'] = String(draft.step)
    st['sn.employee.seqLen'] = String(draft.seqLen)
  } else {
    st['sn.bill.prefixMode'] = draft.prefixMode
    st['sn.bill.timeMode'] = draft.timeMode
    st['sn.bill.serialGroup'] = draft.serialGroup
    st['sn.bill.seqLen'] = String(draft.seqLen)
  }
  dialogVisible.value = false
}

async function load() {
  loading.value = true
  try {
    const res = await api.get('/api/v1/settings')
    if (res.data.code === 0 || res.data.code === 200) {
      Object.assign(st, DEFAULTS, res.data.data || {})
    }
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    // 列表页仅商品提供自动编号开关，其余对象自动编号恒开启
    for (const k of ['sn.customer.auto', 'sn.supplier.auto', 'sn.employee.auto', 'sn.approval.auto']) {
      st[k] = '1'
    }
    const res = await api.put('/api/v1/settings', { ...st })
    if (res.data.code === 0 || res.data.code === 200) ElMessage.success('已保存')
    else ElMessage.error(res.data.message || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.numbering-settings { max-width: 860px; }
.rule-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 26px 8px;
  border-bottom: 1px solid #f0f2f5;
}
.rule-label { font-size: 15px; font-weight: 600; color: #1f2329; }
.rule-actions { display: flex; align-items: center; gap: 20px; }
.set-link { font-size: 14px; }
.preview-text { font-weight: 600; color: #303133; font-size: 15px; }
.help-icon { color: #3b5bfd; vertical-align: -2px; margin-left: 2px; }
.hint { color: #909399; font-size: 12px; }
</style>
