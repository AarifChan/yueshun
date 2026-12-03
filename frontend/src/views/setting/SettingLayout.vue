<template>
  <div class="setting-layout">
    <div class="setting-header">
      <h2 class="setting-title">设置</h2>
    </div>
    <div class="setting-main">
      <aside class="setting-menu">
        <template v-for="item in menu" :key="item.path || item.title">
          <div
            class="menu-item"
            :class="{ active: isParentActive(item), open: item.children && rightsOpen }"
            @click="onParentClick(item)"
          >
            <el-icon :size="17"><component :is="item.icon" /></el-icon>
            <span>{{ item.title }}</span>
          </div>
          <div v-if="item.children && rightsOpen" class="sub-menu">
            <div
              v-for="child in item.children"
              :key="child.path"
              class="sub-item"
              :class="{ active: route.path === child.path }"
              @click.stop="go(child.path)"
            >
              {{ child.title }}
            </div>
          </div>
        </template>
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
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

const rightsPaths = ['/setting/app-rights', '/setting/rights-group', '/setting/employee-rights']

const menu = [
  { title: '基础设置', icon: 'SetUp', path: '/setting/basic' },
  { title: '采购设置', icon: 'ShoppingCart', path: '/setting/purchase' },
  { title: '销售设置', icon: 'Sell', path: '/setting/sale' },
  { title: '库存设置', icon: 'Box', path: '/setting/inventory' },
  { title: '商城设置', icon: 'Shop', path: '/setting/mall' },
  { title: 'CRM设置', icon: 'UserFilled', path: '/setting/crm' },
  { title: '仓配设置', icon: 'Van', path: '/setting/warehouse-dist' },
  { title: '打印设置', icon: 'Printer', path: '/setting/print' },
  {
    title: '权限设置',
    icon: 'Lock',
    path: '/setting/employee-rights',
    children: [
      { title: '应用授权', path: '/setting/app-rights' },
      { title: '权限组', path: '/setting/rights-group' },
      { title: '职员权限', path: '/setting/employee-rights' },
    ],
  },
  { title: '企业设置', icon: 'OfficeBuilding', path: '/setting/enterprise' },
]

const rightsOpen = ref(rightsPaths.includes(route.path))

watch(() => route.path, (p) => {
  if (rightsPaths.includes(p)) rightsOpen.value = true
})

function isParentActive(item: { path?: string; children?: { path: string }[] }) {
  if (item.children) return rightsPaths.includes(route.path)
  return route.path === item.path
}

function onParentClick(item: { path?: string; children?: { path: string }[] }) {
  if (item.children) {
    rightsOpen.value = true
    if (!rightsPaths.includes(route.path)) go('/setting/app-rights')
    return
  }
  if (item.path && item.path !== route.path) go(item.path)
}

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
.sub-menu {
  margin: 0 0 8px 28px;
}
.sub-item {
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 13px;
  color: #303133;
  cursor: pointer;
  margin-bottom: 2px;
}
.sub-item:hover {
  background: #f5f7fa;
}
.sub-item.active {
  color: #1447ff;
  font-weight: 600;
  background: #f0f3ff;
}
.setting-content {
  flex: 1;
  min-width: 0;
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
}
</style>
