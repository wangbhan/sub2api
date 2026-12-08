<template>
  <p v-if="loading" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
  <div v-else-if="error" class="space-y-2">
    <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <button type="button" class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
  </div>
  <EnterpriseSharedKeys v-else :entries="entries" />
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { enterpriseAPI, type EnterpriseSharedKey } from '@/api/enterprise'
import EnterpriseSharedKeys from '@/components/keys/EnterpriseSharedKeys.vue'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const entries = ref<EnterpriseSharedKey[]>([])
const loading = ref(true)
const error = ref('')
let request: AbortController | undefined

async function load() {
  request?.abort()
  request = new AbortController()
  const { signal } = request
  loading.value = true
  error.value = ''
  try {
    const keys = await enterpriseAPI.receivedKeys(signal)
    if (!signal.aborted) entries.value = keys
  } catch (cause) {
    if (!signal.aborted) error.value = extractApiErrorMessage(cause, t('enterprise.error'))
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

onMounted(load)
onUnmounted(() => request?.abort())
</script>
