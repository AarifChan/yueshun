<script lang="ts" setup>
import type { IMallInvoice } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { createMallInvoice, deleteMallInvoice, getMallInvoices } from '@/api/mall-me'

definePage({
  style: { navigationBarTitleText: '发票信息' },
})

const list = ref<IMallInvoice[]>([])
const loading = ref(false)
const showForm = ref(false)
const form = ref({
  titleType: 'company',
  title: '',
  taxNo: '',
  bankName: '',
  bankAccount: '',
  address: '',
  phone: '',
  isDefault: 1,
})

async function load() {
  loading.value = true
  try {
    list.value = (await getMallInvoices()) || []
  }
  finally {
    loading.value = false
  }
}

async function save() {
  if (!form.value.title.trim()) {
    uni.showToast({ title: '请填写发票抬头', icon: 'none' })
    return
  }
  await createMallInvoice(form.value)
  showForm.value = false
  form.value = { titleType: 'company', title: '', taxNo: '', bankName: '', bankAccount: '', address: '', phone: '', isDefault: 1 }
  await load()
}

async function remove(item: IMallInvoice) {
  const confirm = await uni.showModal({ title: '提示', content: '删除该发票信息？' })
  if (!confirm.confirm) {
    return
  }
  await deleteMallInvoice(item.id)
  await load()
}

onShow(() => {
  void load()
})
</script>

<template>
  <view class="min-h-screen bg-#F5F6F8 pb-24px">
    <view class="px-12px py-12px">
      <view class="rounded-8px bg-#2F6BFF py-10px text-center text-14px text-white" @click="showForm = !showForm">
        {{ showForm ? '收起' : '新增发票信息' }}
      </view>
    </view>
    <view v-if="showForm" class="mx-12px mb-12px rounded-10px bg-white p-14px text-14px">
      <input v-model="form.title" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="发票抬头">
      <input v-model="form.taxNo" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="税号">
      <input v-model="form.bankName" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="开户银行">
      <input v-model="form.bankAccount" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="银行账号">
      <input v-model="form.address" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="地址">
      <input v-model="form.phone" class="mb-12px border-b border-#E5E7EB py-8px" placeholder="电话">
      <view class="rounded-8px bg-#2F6BFF py-8px text-center text-white" @click="save">
        保存
      </view>
    </view>
    <view v-if="!list.length && !loading && !showForm" class="py-80px text-center text-13px text-#9CA3AF">
      暂无发票信息
    </view>
    <view v-for="item in list" :key="item.id" class="mx-12px mt-12px rounded-10px bg-white px-14px py-14px">
      <view class="flex items-center justify-between">
        <view class="text-15px text-#111827 font-medium">
          {{ item.title }}
        </view>
        <view v-if="item.isDefault" class="text-11px text-#2F6BFF">
          默认
        </view>
      </view>
      <view class="mt-6px text-12px text-#6B7280">
        {{ item.taxNo || '未填写税号' }}
      </view>
      <view class="mt-8px text-right text-12px text-#9CA3AF" @click="remove(item)">
        删除
      </view>
    </view>
  </view>
</template>
