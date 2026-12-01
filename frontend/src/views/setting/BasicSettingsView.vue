<template>
  <div class="page">
    <div class="page-header">
      <h2 class="page-title">基础设置</h2>
    </div>
    <el-card>
      <el-tabs v-model="tab">
        <el-tab-pane label="功能配置" name="function">
          <SettingsForm v-if="tab === 'function'" :fields="functionFields" />
        </el-tab-pane>
        <el-tab-pane label="编号设置" name="number">
          <NumberingSettings v-if="tab === 'number'" />
        </el-tab-pane>
        <el-tab-pane label="开单设置" name="bill">
          <BillSettings v-if="tab === 'bill'" />
        </el-tab-pane>
        <el-tab-pane label="聊天工具设置" name="chat">
          <el-alert type="info" :closable="false" title="聊天工具（侧边栏）使用说明" />
          <div class="chat-doc">
            <h3>场景说明</h3>
            <p>聊天工具侧边栏用于在企业微信/微信客服会话中快速查看客户信息、往来单据与商品，支持聊天中直接开单。</p>
            <h3>设置步骤</h3>
            <ol>
              <li>在企业微信管理后台「应用管理」中创建自建应用，获取 CorpID 与 Secret；</li>
              <li>在「企业设置 → 企业信息」中填写企业微信 CorpID；</li>
              <li>将侧边栏页面地址配置到企业微信聊天工具栏；</li>
              <li>职员在企业微信中登录后即可在会话侧边栏使用。</li>
            </ol>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import SettingsForm, { type SettingField } from './SettingsForm.vue'
import NumberingSettings from './NumberingSettings.vue'
import BillSettings from './BillSettings.vue'

const tab = ref('function')

const functionFields: SettingField[] = [
  { key: 'base.qtyDecimals', label: '数量小数位数', type: 'number', min: 0, max: 4, default: '2', hint: '单据中商品数量允许的小数位数' },
  { key: 'base.priceDecimals', label: '价格小数位数', type: 'number', min: 0, max: 4, default: '2' },
  { key: 'base.discountDecimals', label: '折扣小数位数', type: 'number', min: 0, max: 4, default: '2' },
  { key: 'base.thirdPartySettlement', label: '启用第三方结算', type: 'switch' },
  { key: 'base.accountPeriod', label: '启用账期', type: 'switch', hint: '开启后单据可设置账期与到期日' },
  { key: 'base.batchManage', label: '启用批次管理', type: 'switch', hint: '开启后商品支持批次号/生产日期管理' },
  { key: 'base.productRecommend', label: '商品推荐设置', type: 'select', default: 'none', options: [
    { label: '不启用', value: 'none' },
    { label: '按销量推荐', value: 'sales' },
    { label: '按关联商品推荐', value: 'relation' },
  ] },
]

</script>

<style scoped>
.page { display: flex; flex-direction: column; gap: 12px; }
.page-header { display: flex; justify-content: space-between; align-items: center; }
.page-title { font-size: 18px; font-weight: 600; margin: 0; }
.chat-doc { padding: 16px 8px; line-height: 1.9; color: #606266; }
.chat-doc h3 { margin: 12px 0 4px; color: #303133; }
.chat-doc ol { padding-left: 20px; }
</style>
