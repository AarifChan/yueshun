<template>
  <div class="setting-layout">
    <div class="setting-header">
      <h2 class="setting-title">设置</h2>
    </div>
    <div class="setting-main">
      <aside class="setting-menu">
        <div
          v-for="item in menu"
          :key="item.path"
          class="menu-item"
          :class="{ active: route.path === item.path }"
          @click="go(item.path)"
        >
          <el-icon :size="17"><component :is="item.icon" /></el-icon>
          <span>{{ item.title }}</span>
        </div>
      </aside>
      <div class="setting-content">
        <router-view v-slot="{ Component }">
          <component :is="Component" :key="route.fullPath" />
        </router-view>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

const menu = [
  { title: '基础设置', icon: 'SetUp', path: '/setting/basic' },
  { title: '采购设置', icon: 'ShoppingCart', path: '/setting/purchase' },
  { title: '销售设置', icon: 'Sell', path: '/setting/sale' },
  { title: '库存设置', icon: 'Box', path: '/setting/inventory' },
  { title: '商城设置', icon: 'Shop', path: '/setting/mall' },
  { title: 'CRM设置', icon: 'UserFilled', path: '/setting/crm' },
  { title: '仓配设置', icon: 'Van', path: '/setting/warehouse-dist' },
  { title: '打印设置', icon: 'Printer', path: '/setting/print' },
  { title: '权限设置', icon: 'Lock', path: '/setting/employee-rights' },
  { title: '应用授权', icon: 'Key', path: '/setting/app-rights' },
  { title: '企业设置', icon: 'OfficeBuilding', path: '/setting/enterprise' },
]

function go(path: string) {
  if (path !== route.path) router.push(path)
}
</script>

<style scoped>
.setting-layout {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  background: #fff;
  border-radius: 8px;
}
.setting-header {
  padding: 18px 24px 14px;
  border-bottom: 1px solid #ebeef5;
}
.setting-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}
.setting-main {
  display: flex;
  flex: 1;
  min-height: 0;
}
.setting-menu {
  width: 220px;
  flex-shrink: 0;
  padding: 12px 8px;
  border-right: 1px solid #ebeef5;
}
.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 16px;
  margin-bottom: 4px;
  border-radius: 8px;
  font-size: 14px;
  color: #303133;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}
.menu-item:hover {
  background: #f5f7fa;
}
.menu-item.active {
  background: #eef1fe;
  color: #3b5bfd;
  font-weight: 600;
}
.setting-content {
  flex: 1;
  min-width: 0;
  padding: 16px 20px;
}
</style>
