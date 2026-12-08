<template>
  <section class="space-y-2">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h3 class="input-label">{{ t('enterprise.accountPermission') }}</h3>
        <p class="text-xs text-gray-500">{{ t('enterprise.accountPermissionHint') }}</p>
      </div>
      <p v-if="loading && enabled === null" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
      <button v-else class="btn btn-secondary" type="button" :disabled="loading" @click="updatePermission">
        {{ t(enabled === null ? 'common.refresh' : enabled ? 'enterprise.revokeAccount' : 'enterprise.grantAccount') }}
      </button>
    </div>
    <p v-if="enabled !== null" class="text-sm text-gray-500">
      {{ t(enabled ? 'enterprise.accountGranted' : 'enterprise.accountNotGranted') }}
    </p>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getEnterpriseAccount, setEnterpriseAccount } from '@/api/admin/users'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ userId: number }>()
const { t } = useI18n()
const enabled = ref<boolean | null>(null)
const loading = ref(false)
const error = ref('')

async function updatePermission() {
  loading.value = true
  error.value = ''
  try {
    enabled.value = enabled.value === null
      ? await getEnterpriseAccount(props.userId)
      : await setEnterpriseAccount(props.userId, !enabled.value)
  } catch (cause) {
    error.value = extractApiErrorMessage(cause, t('enterprise.error'))
  } finally {
    loading.value = false
  }
}

onMounted(updatePermission)
</script>
