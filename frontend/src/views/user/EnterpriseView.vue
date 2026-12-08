<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ company?.name ?? t('enterprise.title') }}</h1>
          <span v-if="company" class="text-sm text-gray-500 dark:text-gray-400">
            {{ t(`enterprise.status.${company.status}`) }}
          </span>
        </div>
        <button class="btn btn-secondary" :disabled="busy" :title="t('common.refresh')" :aria-label="t('common.refresh')" @click="run(() => load())">
          <Icon name="refresh" size="sm" />
        </button>
      </div>

      <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-if="invitedEmail" role="status" class="text-sm text-green-700 dark:text-green-400">
        {{ t('enterprise.inviteSent', { email: invitedEmail }) }}
      </p>
      <p v-if="busy && !dashboard" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>

      <div v-if="dashboard && !company" class="grid gap-6 sm:grid-cols-2">
        <form class="space-y-3" @submit.prevent="run(async () => { await enterpriseAPI.create(enterpriseName.trim()); await load() })">
          <h2 class="font-semibold">{{ t('enterprise.create') }}</h2>
          <label for="enterprise-name" class="input-label">{{ t('enterprise.name') }}</label>
          <input id="enterprise-name" v-model="enterpriseName" required maxlength="100" class="input" />
          <button :disabled="busy" class="btn btn-primary">{{ t('enterprise.create') }}</button>
        </form>
        <section v-if="dashboard.invitations.length" class="space-y-3">
          <h2 class="font-semibold">{{ t('enterprise.invitations') }}</h2>
          <ul class="divide-y divide-gray-200 dark:divide-dark-700">
            <li v-for="invite in dashboard.invitations" :key="invite.id" class="flex flex-wrap items-center justify-between gap-2 py-2">
              <div>
                <p class="text-sm font-medium">{{ invite.enterprise_name }}</p>
                <p class="text-xs text-gray-500">{{ t('enterprise.inviteExpires', { time: timestamp(invite.expires_at) }) }}</p>
              </div>
              <div class="flex gap-2">
                <button :disabled="busy" class="btn btn-secondary" @click="respondToInvite(invite.id, false)">{{ t('enterprise.decline') }}</button>
                <button :disabled="busy" class="btn btn-primary" @click="respondToInvite(invite.id, true)">{{ t('enterprise.join') }}</button>
              </div>
            </li>
          </ul>
        </section>
      </div>

      <template v-if="dashboard && company">
        <section v-if="company.is_owner" class="border-t border-gray-200 pt-4 dark:border-dark-700">
          <h2 class="font-semibold">{{ t('enterprise.sharedBalance') }}</h2>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{{ usd(company.balance ?? 0) }}</p>
        </section>

        <section v-if="company.is_owner" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <h2 class="font-semibold">{{ t('enterprise.members') }}</h2>
          <form class="flex flex-wrap items-end gap-2" @submit.prevent="sendInvite">
            <div class="w-full sm:max-w-xs">
              <label for="enterprise-email" class="input-label">{{ t('enterprise.inviteEmail') }}</label>
              <input id="enterprise-email" v-model="inviteEmail" type="email" required maxlength="255" class="input" />
            </div>
            <button :disabled="busy" class="btn btn-primary">{{ t('enterprise.invite') }}</button>
          </form>
          <ul class="divide-y divide-gray-200 dark:divide-dark-700">
            <li v-for="member in dashboard.members" :key="member.id" class="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
              <div class="min-w-0 break-all">{{ member.email }} · {{ t(`enterprise.status.${member.status}`) }}</div>
              <div v-if="member.user_id !== company.owner_user_id && member.status !== 'removed'" class="flex flex-wrap gap-2">
                <button :disabled="busy" class="btn btn-secondary" @click="changeMember(member.id, member.status === 'active' ? 'disabled' : 'active')">
                  {{ t(member.status === 'active' ? 'enterprise.disable' : 'enterprise.enable') }}
                </button>
                <button :disabled="busy" class="btn btn-secondary" @click="memberToRemove = member.id">{{ t('enterprise.remove') }}</button>
              </div>
            </li>
          </ul>
        </section>

        <section v-if="company.is_owner" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <h2 class="font-semibold">{{ t('enterprise.groups') }}</h2>
          <div class="grid gap-2 sm:grid-cols-2">
            <label v-for="group in dashboard.groups" :key="group.id" class="flex items-center gap-2 text-sm">
              <input type="checkbox" :checked="group.enabled" :disabled="busy" @change="changeGroup(group.id, group.enabled, $event)" />
              <span>{{ group.name }} <span class="text-gray-500">({{ group.platform }})</span></span>
            </label>
          </div>
          <p v-if="dashboard.groups.length === 0" class="text-sm text-gray-500">{{ t('enterprise.noGroups') }}</p>
        </section>

        <section v-if="company.is_owner && company.status === 'active'" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <div class="flex items-center justify-between gap-2">
            <h2 class="font-semibold">{{ t('enterprise.createKey') }}</h2>
            <RouterLink to="/keys" class="text-sm text-primary-600 dark:text-primary-400">{{ t('nav.apiKeys') }}</RouterLink>
          </div>
          <form v-if="enabledGroups.length" class="flex flex-wrap items-end gap-2" @submit.prevent="createKey">
            <div class="w-full sm:max-w-xs">
              <label for="enterprise-key-name" class="input-label">{{ t('enterprise.keyName') }}</label>
              <input id="enterprise-key-name" v-model="keyName" class="input" required maxlength="100" />
            </div>
            <div class="w-full sm:max-w-xs">
              <label for="enterprise-key-group" class="input-label">{{ t('enterprise.group') }}</label>
              <select id="enterprise-key-group" v-model="keyGroup" class="input" required>
                <option disabled value="">{{ t('keys.selectGroup') }}</option>
                <option v-for="group in enabledGroups" :key="group.id" :value="group.id">{{ group.name }}</option>
              </select>
            </div>
            <button :disabled="busy" class="btn btn-primary">{{ t('enterprise.createKey') }}</button>
          </form>
          <p v-else class="text-sm text-gray-500">{{ t('enterprise.noGroups') }}</p>
        </section>

        <section v-if="company.status === 'active'" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <h2 class="font-semibold">{{ t('enterprise.sharedKeys') }}</h2>
          <ul v-if="dashboard.keys.length" class="divide-y divide-gray-200 dark:divide-dark-700">
            <li v-for="key in dashboard.keys" :key="key.id" class="space-y-2 py-2">
              <div class="flex items-center justify-between gap-2">
                <span class="min-w-0 break-words text-sm">{{ key.name }} · {{ key.group_name }}</span>
                <button class="btn btn-secondary" :disabled="busy" @click="toggleKey(key.id)">
                  {{ t(revealedKey?.id === key.id ? 'enterprise.hideKey' : 'enterprise.revealKey') }}
                </button>
              </div>
              <div v-if="revealedKey?.id === key.id" class="flex items-center gap-2">
                <input :aria-label="t('enterprise.sharedKeys')" :value="revealedKey.value" readonly class="input font-mono" />
                <button class="btn btn-secondary" :aria-label="t('common.copy')" @click="copyToClipboard(revealedKey.value)">
                  <Icon name="copy" size="sm" />
                </button>
              </div>
            </li>
          </ul>
          <p v-else class="text-sm text-gray-500">{{ t('enterprise.noSharedKeys') }}</p>
        </section>

        <section v-if="company.is_owner" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <h2 class="font-semibold">{{ t('enterprise.usage') }}</h2>
          <ul v-if="dashboard.totals.length" class="divide-y divide-gray-200 dark:divide-dark-700">
            <li v-for="total in dashboard.totals" :key="total.user_id" class="flex justify-between gap-2 py-2 text-sm">
              <span class="min-w-0 break-all">{{ memberName(total.user_id) }}</span>
              <span class="shrink-0 tabular-nums">{{ usd(total.cost_usd) }} · {{ t('enterprise.requestCount', { count: total.requests }) }}</span>
            </li>
          </ul>
          <div v-if="dashboard.charges.length" class="overflow-x-auto">
            <table class="w-full border-collapse text-left text-sm">
              <thead class="text-gray-500"><tr>
                <th scope="col" class="px-2 py-2">{{ t('enterprise.time') }}</th>
                <th scope="col" class="px-2 py-2">{{ t('enterprise.member') }}</th>
                <th scope="col" class="px-2 py-2">{{ t('enterprise.model') }}</th>
                <th scope="col" class="px-2 py-2 text-right">{{ t('enterprise.cost') }}</th>
              </tr></thead>
              <tbody class="divide-y divide-gray-200 dark:divide-dark-700">
                <tr v-for="charge in dashboard.charges" :key="charge.id">
                  <td class="whitespace-nowrap px-2 py-2">{{ timestamp(charge.created_at) }}</td>
                  <td class="max-w-64 break-all px-2 py-2">{{ memberName(charge.user_id) }}</td>
                  <td class="max-w-64 break-all px-2 py-2">{{ charge.model }}</td>
                  <td class="whitespace-nowrap px-2 py-2 text-right tabular-nums">{{ usd(charge.cost_usd) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="text-sm text-gray-500">{{ t('enterprise.noUsage') }}</p>
          <button v-if="hasMore" :disabled="busy" class="btn btn-secondary" @click="loadMore">{{ t('enterprise.loadMore') }}</button>
        </section>
      </template>

      <ConfirmDialog
        :show="memberToRemove !== null"
        :title="t('enterprise.remove')"
        :message="t('enterprise.removePrompt')"
        :confirm-text="t('enterprise.remove')"
        danger
        @cancel="memberToRemove = null"
        @confirm="confirmRemoval"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { enterpriseAPI, type EnterpriseDashboard, type MemberStatus } from '@/api/enterprise'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useClipboard } from '@/composables/useClipboard'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n()
const { copyToClipboard } = useClipboard()
const dashboard = ref<EnterpriseDashboard | null>(null)
const company = computed(() => dashboard.value?.enterprise)
const enabledGroups = computed(() => dashboard.value?.groups.filter((group) => group.enabled && group.eligible) ?? [])
const memberNames = computed(() => new Map(dashboard.value?.members.map((member) => [member.user_id, member.email])))
const busy = ref(false)
const error = ref('')
const enterpriseName = ref('')
const inviteEmail = ref('')
const invitedEmail = ref('')
const memberToRemove = ref<number | null>(null)
const keyName = ref('')
const keyGroup = ref<number | ''>('')
const revealedKey = ref<{ id: number; value: string } | null>(null)
const hasMore = ref(false)
const moneyFormatter = computed(() => new Intl.NumberFormat(locale.value, {
  style: 'currency', currency: 'USD', maximumFractionDigits: 8,
}))

function usd(amount: number) { return moneyFormatter.value.format(amount) }
function timestamp(value: string) { return new Date(value).toLocaleString(locale.value) }
function memberName(id: number) {
  return memberNames.value.get(id) ?? `#${id}`
}

async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await action()
  } catch (cause) {
    error.value = extractApiErrorMessage(cause, t('enterprise.error'), {
      ENTERPRISE_INVITEE_NOT_FOUND: t('enterprise.inviteeNotFound'),
    })
  } finally {
    busy.value = false
  }
}

async function load(before = 0) {
  revealedKey.value = null
  const data = await enterpriseAPI.dashboard(before)
  hasMore.value = data.charges.length === 50
  if (before && dashboard.value?.enterprise?.id === data.enterprise?.id) {
    data.charges = [...(dashboard.value?.charges ?? []), ...data.charges]
  }
  dashboard.value = data
  if (!enabledGroups.value.some((group) => group.id === keyGroup.value)) keyGroup.value = ''
}

function sendInvite() {
  void run(async () => {
    invitedEmail.value = ''
    const email = inviteEmail.value.trim()
    await enterpriseAPI.invite(email)
    invitedEmail.value = email
    inviteEmail.value = ''
  })
}

function respondToInvite(id: number, accept: boolean) {
  void run(async () => {
    await enterpriseAPI.respondToInvite(id, accept)
    await load()
  })
}

function toggleKey(id: number) {
  if (revealedKey.value?.id === id) {
    revealedKey.value = null
    return
  }
  void run(async () => {
    revealedKey.value = null
    revealedKey.value = { id, value: await enterpriseAPI.revealKey(id) }
  })
}

function loadMore() {
  const charges = dashboard.value?.charges ?? []
  const oldest = charges[charges.length - 1]
  if (oldest) void run(() => load(oldest.id))
}

function changeMember(id: number, status: MemberStatus) {
  return run(async () => {
    await enterpriseAPI.setMemberStatus(id, status)
    await load()
  })
}

function confirmRemoval() {
  const id = memberToRemove.value
  memberToRemove.value = null
  if (id !== null) void changeMember(id, 'removed')
}

function changeGroup(id: number, enabled: boolean, event: Event) {
  const input = event.target as HTMLInputElement
  input.checked = enabled
  void run(async () => {
    await enterpriseAPI.setGroup(id, !enabled)
    await load()
  })
}

function createKey() {
  const group = keyGroup.value
  if (group === '') return
  void run(async () => {
    await enterpriseAPI.createKey(keyName.value.trim(), group)
    keyName.value = ''
    await load()
  })
}

onMounted(() => { void run(() => load()) })
</script>
