<template>
  <div>
    <div class="table-header">
      <span>商品明细</span>
      <el-button type="primary" size="small" @click="$emit('add')" :disabled="!editable">添加行</el-button>
    </div>
    <el-table :data="items" border size="small">
      <el-table-column type="index" width="50" />
      <el-table-column label="商品" min-width="200">
        <template #default="{ row }">
          <RemoteSelect
            v-if="editable"
            v-model="row.productId"
            api-url="/api/v1/products"
            :params="productParams"
            placeholder="选择商品"
          />
          <span v-else>{{ row.productName || row.productId }}</span>
        </template>
      </el-table-column>
      <el-table-column label="数量" width="120">
        <template #default="{ row }">
          <el-input-number v-if="editable" v-model="row.quantity" :min="0" :precision="2" controls-position="right" style="width: 100%" />
          <span v-else>{{ row.quantity }}</span>
        </template>
      </el-table-column>
      <el-table-column label="单价" width="120">
        <template #default="{ row }">
          <el-input-number v-if="editable" v-model="row.price" :min="0" :precision="2" controls-position="right" style="width: 100%" />
          <span v-else>{{ row.price }}</span>
        </template>
      </el-table-column>
      <el-table-column label="金额" width="120">
        <template #default="{ row }">
          {{ ((row.quantity || 0) * (row.price || 0)).toFixed(2) }}
        </template>
      </el-table-column>
      <el-table-column label="备注" min-width="150">
        <template #default="{ row }">
          <el-input v-if="editable" v-model="row.remark" size="small" />
          <span v-else>{{ row.remark }}</span>
        </template>
      </el-table-column>
      <el-table-column v-if="editable" label="操作" width="80" fixed="right">
        <template #default="{ $index }">
          <el-button type="danger" size="small" @click="$emit('remove', $index)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <div class="summary">
      <span>合计数量: {{ totalQuantity.toFixed(2) }}</span>
      <span>合计金额: {{ totalAmount.toFixed(2) }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import RemoteSelect from './RemoteSelect.vue'
import { useSettingsStore } from '@/stores/settings'

interface Props {
  items: Record<string, any>[]
  editable: boolean
}

const props = defineProps<Props>()
defineEmits<{
  (e: 'add'): void
  (e: 'remove', index: number): void
}>()

const settingsStore = useSettingsStore()

// 商品搜索设置（bill.productSearchScope）：开单选商品时的搜索范围
const productParams = computed(() => {
  const scope = settingsStore.get('bill.productSearchScope', 'all')
  return scope === 'all' ? {} : { scope }
})

// 开单重复选择商品设置（bill.duplicateProduct）：prompt 提示确认 / merge 合并数量 / newRow 新增一行 / forbid 禁止重复
let handlingDup = false
watch(
  () => props.items.map((i) => i.productId),
  async (newIds, oldIds) => {
    if (!props.editable || handlingDup) return
    const changed = newIds.findIndex((v, i) => v && v !== oldIds?.[i])
    if (changed === -1) return
    const dupIndex = newIds.findIndex((v, i) => v && v === newIds[changed] && i !== changed)
    if (dupIndex === -1) return
    const mode = settingsStore.get('bill.duplicateProduct', 'prompt')
    if (mode === 'newRow') return
    const row = props.items[changed]
    if (mode === 'merge') {
      const qty = row.quantity || 1
      props.items[dupIndex].quantity = (props.items[dupIndex].quantity || 0) + qty
      props.items.splice(changed, 1)
      ElMessage.success('已合并到相同商品行')
      return
    }
    if (mode === 'forbid') {
      row.productId = undefined
      ElMessage.warning('该商品已存在，禁止重复选择')
      return
    }
    // prompt：每次选择都需要提示确认
    handlingDup = true
    try {
      await ElMessageBox.confirm('该商品已存在，是否继续添加？', '重复选择商品', {
        type: 'warning',
        confirmButtonText: '继续添加',
        cancelButtonText: '取消',
      })
    } catch {
      row.productId = undefined
    } finally {
      handlingDup = false
    }
  }
)

const totalQuantity = computed(() =>
  props.items.reduce((sum, item) => sum + (item.quantity || 0), 0)
)

const totalAmount = computed(() =>
  props.items.reduce((sum, item) => sum + (item.quantity || 0) * (item.price || 0), 0)
)
</script>

<style scoped>
.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.summary {
  margin-top: 8px;
  text-align: right;
  font-weight: bold;
}
.summary span {
  margin-left: 24px;
}
</style>
