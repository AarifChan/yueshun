<template>
  <div v-loading="loading" class="bill-settings">
    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">启用折扣</div>
        <div class="rule-desc">启用后，业务单据中将显示折扣信息；关闭后开单页面隐藏折扣录入</div>
      </div>
      <el-switch :model-value="st['bill.enableDiscount'] === '1'" @change="(v: boolean) => (st['bill.enableDiscount'] = v ? '1' : '0')" />
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">商品搜索设置</div>
      </div>
      <el-button link type="primary" class="set-link" @click="searchDialog = true">设置</el-button>
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">启用单据连续新增</div>
        <div class="rule-desc">开启：单据保存后跳转至空白新增页；关闭：单据保存后停留在当前详情页</div>
      </div>
      <el-switch :model-value="st['bill.continuousCreate'] === '1'" @change="(v: boolean) => (st['bill.continuousCreate'] = v ? '1' : '0')" />
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">业务草稿的录单时间取系统时间</div>
        <div class="rule-desc">启用后，业务草稿打开或过账时，录单时间自动更新为系统时间；关闭后，录单时间保持原时间不变</div>
      </div>
      <el-switch :model-value="st['bill.draftUseSystemTime'] === '1'" @change="(v: boolean) => (st['bill.draftUseSystemTime'] = v ? '1' : '0')" />
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">日期选择精确到时分</div>
      </div>
      <el-switch :model-value="st['bill.datetimePrecision'] === '1'" @change="(v: boolean) => (st['bill.datetimePrecision'] = v ? '1' : '0')" />
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">开单重复选择商品设置</div>
      </div>
      <el-select v-model="st['bill.duplicateProduct']" style="width: 280px">
        <el-option label="每次选择都需要提示确认" value="prompt" />
        <el-option label="合并数量" value="merge" />
        <el-option label="新增一行" value="newRow" />
        <el-option label="禁止重复" value="forbid" />
      </el-select>
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">单据列表默认显示顺序设置</div>
        <div class="rule-desc">可以设置销售订单、销售出库单、销售退货单、收款单、付款单列表的默认显示顺序</div>
      </div>
      <el-select v-model="st['bill.listDefaultOrder']" style="width: 280px">
        <el-option label="按录单时间降序排序" value="created_desc" />
        <el-option label="按单据日期降序排序" value="date_desc" />
        <el-option label="按单据编号降序排序" value="no_desc" />
      </el-select>
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">开单页收/付款金额默认带入本单应收/应付金额</div>
      </div>
      <el-switch :model-value="st['bill.defaultPayAmount'] === '1'" @change="(v: boolean) => (st['bill.defaultPayAmount'] = v ? '1' : '0')" />
    </div>

    <div class="rule-row">
      <div class="rule-info">
        <div class="rule-title">单据自定义字段</div>
      </div>
      <el-button link type="primary" class="set-link" @click="openCustomFields">设置</el-button>
    </div>

    <el-button type="primary" :loading="saving" style="margin-top: 8px" @click="save">保存</el-button>

    <!-- 商品搜索设置 -->
    <el-dialog v-model="searchDialog" title="商品搜索设置" width="480px" append-to-body>
      <el-form label-width="100px">
        <el-form-item label="搜索范围">
          <el-select v-model="st['bill.productSearchScope']" style="width: 100%">
            <el-option label="搜索全部商品" value="all" />
            <el-option label="仅搜索有库存商品" value="inStock" />
            <el-option label="仅搜索上架商品" value="onShelf" />
          </el-select>
        </el-form-item>
        <el-form-item label=" ">
          <span class="hint">设置开单选择商品时的搜索范围</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="searchDialog = false">确 定</el-button>
      </template>
    </el-dialog>

    <!-- 单据自定义字段 -->
    <el-dialog v-model="cfDialog" title="单据自定义字段" width="760px" append-to-body>
      <div class="cf-header">
        <el-button type="primary" size="small" @click="openCfEdit()">新增字段</el-button>
      </div>
      <el-table :data="cfList" v-loading="cfLoading" size="small" border>
        <el-table-column prop="name" label="字段名称" min-width="120" />
        <el-table-column prop="fieldType" label="类型" width="80">
          <template #default="{ row }">{{ { text: '文本', number: '数字', date: '日期', select: '下拉' }[row.fieldType as string] || row.fieldType }}</template>
        </el-table-column>
        <el-table-column prop="options" label="下拉选项" min-width="140" show-overflow-tooltip />
        <el-table-column label="必填" width="70">
          <template #default="{ row }">
            <el-tag :type="row.required ? 'danger' : 'info'" size="small">{{ row.required ? '是' : '否' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="启用" width="70">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'" size="small">{{ row.enabled ? '是' : '否' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="操作" width="130">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="openCfEdit(row)">编辑</el-button>
            <el-button link type="danger" size="small" @click="removeCf(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button type="primary" @click="cfDialog = false">关 闭</el-button>
      </template>
    </el-dialog>

    <!-- 自定义字段编辑 -->
    <el-dialog v-model="cfEditDialog" :title="cfForm.id ? '编辑字段' : '新增字段'" width="480px" append-to-body>
      <el-form label-width="90px">
        <el-form-item label="字段名称" required>
          <el-input v-model="cfForm.name" maxlength="64" />
        </el-form-item>
        <el-form-item label="字段类型">
          <el-select v-model="cfForm.fieldType" style="width: 100%">
            <el-option label="文本" value="text" />
            <el-option label="数字" value="number" />
            <el-option label="日期" value="date" />
            <el-option label="下拉" value="select" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="cfForm.fieldType === 'select'" label="下拉选项">
          <el-input v-model="cfForm.options" placeholder="多个选项用逗号分隔" />
        </el-form-item>
        <el-form-item label="默认值">
          <el-input v-model="cfForm.defaultValue" maxlength="255" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="cfForm.sort" :min="0" />
        </el-form-item>
        <el-form-item label=" ">
          <el-checkbox v-model="cfForm.required" label="必填" />
          <el-checkbox v-model="cfForm.enabled" label="启用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="cfEditDialog = false">取 消</el-button>
        <el-button type="primary" :loading="cfSaving" @click="saveCf">确 定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api/client'

// 与后端消费方默认值保持一致
const DEFAULTS: Record<string, string> = {
  'bill.enableDiscount': '1',
  'bill.productSearchScope': 'all',
  'bill.continuousCreate': '1',
  'bill.draftUseSystemTime': '0',
  'bill.datetimePrecision': '1',
  'bill.duplicateProduct': 'prompt',
  'bill.listDefaultOrder': 'created_desc',
  'bill.defaultPayAmount': '0',
}

const st = reactive<Record<string, string>>({ ...DEFAULTS })
const loading = ref(false)
const saving = ref(false)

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
    const res = await api.put('/api/v1/settings', { ...st })
    if (res.data.code === 0 || res.data.code === 200) ElMessage.success('已保存')
    else ElMessage.error(res.data.message || '保存失败')
  } finally {
    saving.value = false
  }
}

// ---- 商品搜索设置 ----
const searchDialog = ref(false)

// ---- 单据自定义字段 ----
interface CfRow {
  id?: number
  name: string
  fieldType: string
  options: string
  defaultValue: string
  required: boolean
  enabled: boolean
  sort: number
}
const cfDialog = ref(false)
const cfLoading = ref(false)
const cfList = ref<CfRow[]>([])
const cfEditDialog = ref(false)
const cfSaving = ref(false)
const cfForm = reactive<CfRow>({ name: '', fieldType: 'text', options: '', defaultValue: '', required: false, enabled: true, sort: 0 })

async function openCustomFields() {
  cfDialog.value = true
  cfLoading.value = true
  try {
    const res = await api.get('/api/v1/custom-fields', { params: { scope: 'bill' } })
    if (res.data.code === 0 || res.data.code === 200) {
      cfList.value = res.data.data?.list || []
    }
  } finally {
    cfLoading.value = false
  }
}

function openCfEdit(row?: CfRow) {
  Object.assign(cfForm, { id: undefined, name: '', fieldType: 'text', options: '', defaultValue: '', required: false, enabled: true, sort: 0 }, row || {})
  cfEditDialog.value = true
}

async function saveCf() {
  if (!cfForm.name.trim()) {
    ElMessage.warning('请填写字段名称')
    return
  }
  cfSaving.value = true
  try {
    const payload = { ...cfForm, scope: 'bill' }
    const res = cfForm.id
      ? await api.put(`/api/v1/custom-fields/${cfForm.id}`, payload)
      : await api.post('/api/v1/custom-fields', payload)
    if (res.data.code === 0 || res.data.code === 200) {
      ElMessage.success('已保存')
      cfEditDialog.value = false
      await openCustomFields()
    } else {
      ElMessage.error(res.data.message || '保存失败')
    }
  } finally {
    cfSaving.value = false
  }
}

async function removeCf(row: CfRow) {
  await ElMessageBox.confirm(`确定删除字段「${row.name}」吗？`, '提示', { type: 'warning' })
  const res = await api.delete(`/api/v1/custom-fields/${row.id}`)
  if (res.data.code === 0 || res.data.code === 200) {
    ElMessage.success('已删除')
    await openCustomFields()
  } else {
    ElMessage.error(res.data.message || '删除失败')
  }
}

onMounted(load)
</script>

<style scoped>
.bill-settings { max-width: 960px; }
.rule-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 24px 8px;
  border-bottom: 1px solid #f0f2f5;
}
.rule-info { flex: 1; min-width: 0; }
.rule-title { font-size: 15px; font-weight: 600; color: #1f2329; }
.rule-desc { margin-top: 6px; font-size: 13px; color: #909399; }
.set-link { font-size: 14px; }
.hint { color: #909399; font-size: 12px; }
.cf-header { margin-bottom: 12px; text-align: right; }
</style>
