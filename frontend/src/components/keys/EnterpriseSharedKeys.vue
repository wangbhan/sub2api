<template>
  <section class="space-y-3">
    <h2 class="font-semibold">{{ t('enterprise.sharedKeys') }}</h2>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <ul v-if="entries.length" class="divide-y divide-gray-200 dark:divide-dark-700">
      <li v-for="key in entries" :key="key.id" class="space-y-2 py-2">
        <div class="flex items-center justify-between gap-2">
          <span class="min-w-0 break-words text-sm">{{ key.name }} · {{ key.group_name }}</span>
          <button class="btn btn-secondary" :disabled="loading" @click="toggleKey(key.id)">
            {{ t(revealed?.id === key.id ? 'enterprise.hideKey' : 'enterprise.revealKey') }}
          </button>
        </div>
        <div v-if="revealed?.id === key.id" class="flex items-center gap-2">
          <input :aria-label="t('enterprise.sharedKeys')" :value="revealed.value" readonly class="input font-mono" />
          <button class="btn btn-secondary" :aria-label="t('common.copy')" @click="copyToClipboard(revealed.value)">
            <Icon name="copy" size="sm" />
          </button>
        </div>
      </li>
    </ul>
    <p v-else class="text-sm text-gray-500">{{ t('enterprise.noSharedKeys') }}</p>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { enterpriseAPI, type EnterpriseSharedKey } from '@/api/enterprise'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ entries: EnterpriseSharedKey[] }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const revealed = ref<{ id: number; value: string } | null>(null)
const error = ref('')
const loading = ref(false)

watch(() => props.entries, () => {
  revealed.value = null
  error.value = ''
})

async function toggleKey(id: number) {
  const previous = revealed.value?.id
  revealed.value = null
  error.value = ''
  if (previous === id) return
  const entries = props.entries
  loading.value = true
  try {
    const value = await enterpriseAPI.revealKey(id)
    if (props.entries === entries) revealed.value = { id, value }
  } catch (cause) {
    if (props.entries === entries) error.value = extractApiErrorMessage(cause, t('enterprise.error'))
  } finally {
    loading.value = false
  }
}
</script>
