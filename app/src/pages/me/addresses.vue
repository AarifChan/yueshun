<script lang="ts" setup>
import type { IMallAddress } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { createMallAddress, deleteMallAddress, getMallAddresses } from '@/api/mall-me'

definePage({
  style: { navigationBarTitleText: '收货信息' },
})

const list = ref<IMallAddress[]>([])
const loading = ref(false)
const showForm = ref(false)
const form = ref({
  name: '',
  phone: '',
  region: '',
  address: '',
  isDefault: 1,
})

async function load() {
  loading.value = true
  try {
    list.value = (await getMallAddresses()) || []
  }
  finally {
    loading.value = false
  }
}

async function save() {
  if (!form.value.name.trim() || !form.value.phone.trim() || !form.value.address.trim()) {
    uni.showToast({ title: '请填写收货人、电话和地址', icon: 'none' })
    return
  }
  await createMallAddress(form.value)
  showForm.value = false
  form.value = { name: '', phone: '', region: '', address: '', isDefault: 1 }
  await load()
}

async function remove(item: IMallAddress) {
  const confirm = await uni.showModal({ title: '提示', content: '删除该收货地址？' })
  if (!confirm.confirm) {
    return
  }
  await deleteMallAddress(item.id)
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
        {{ showForm ? '收起' : '新增收货信息' }}
      </view>
    </view>
    <view v-if="showForm" class="mx-12px mb-12px rounded-10px bg-white p-14px text-14px">
      <input v-model="form.name" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="收货人">
      <input v-model="form.phone" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="手机号">
      <input v-model="form.region" class="mb-10px border-b border-#E5E7EB py-8px" placeholder="所在地区">
      <input v-model="form.address" class="mb-12px border-b border-#E5E7EB py-8px" placeholder="详细地址">
      <view class="rounded-8px bg-#2F6BFF py-8px text-center text-white" @click="save">
        保存
      </view>
    </view>
    <view v-if="!list.length && !loading && !showForm" class="py-80px text-center text-13px text-#9CA3AF">
      暂无收货信息
    </view>
    <view v-for="item in list" :key="item.id" class="mx-12px mt-12px rounded-10px bg-white px-14px py-14px">
      <view class="flex items-center justify-between">
        <view class="text-15px text-#111827 font-medium">
          {{ item.name }} {{ item.phone }}
        </view>
        <view v-if="item.isDefault" class="text-11px text-#2F6BFF">
          默认
        </view>
      </view>
      <view class="mt-6px text-13px text-#6B7280">
        {{ item.region }} {{ item.address }}
      </view>
      <view class="mt-8px text-right text-12px text-#9CA3AF" @click="remove(item)">
        删除
      </view>
    </view>
  </view>
</template>
