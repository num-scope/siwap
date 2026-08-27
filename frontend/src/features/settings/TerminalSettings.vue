<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { toTypedSchema } from '@vee-validate/zod'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { Button } from '../../components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '../../components/ui/form'
import { Input } from '../../components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select'
import { Switch } from '../../components/ui/switch'
import {
  createTerminalProfileFormSchema,
  type TerminalProfileFormValues,
} from '../../domain/formValidation'
import type { Preferences, TerminalAdapter, TerminalProfile } from '../../domain/types'

const props = defineProps<{
  preferences: Preferences
  adapters: TerminalAdapter[]
  terminalProfiles: TerminalProfile[]
  terminalProfileOpen: boolean
  profileDraft: TerminalProfile
  availabilityText: (adapter: TerminalAdapter) => string
}>()

const emit = defineEmits<{
  'change-default-adapter': [id: string]
  'toggle-adapter': [id: string, enabled: boolean]
  'open-profile': [profile?: TerminalProfile]
  'close-profile': []
  'choose-executable': []
  'save-profile': [profile: TerminalProfile]
  'remove-profile': [id: string]
  reorder: [ids: string[]]
  'update-profile-field': [
    key: keyof TerminalProfile,
    value: TerminalProfile[keyof TerminalProfile],
  ]
}>()

const { t } = useI18n({ useScope: 'global' })

const draggableAdapters = computed(() => props.adapters.filter((a) => a.id !== 'auto'))
const localItems = ref<TerminalAdapter[]>([...draggableAdapters.value])
const terminalProfileSchema = computed(() => toTypedSchema(createTerminalProfileFormSchema(t)))
const terminalProfileForm = useForm<TerminalProfileFormValues>({
  validationSchema: terminalProfileSchema,
  initialValues: {
    label: props.profileDraft.label,
    executablePath: props.profileDraft.executablePath,
  },
})

watch(draggableAdapters, (v) => {
  localItems.value = [...v]
})
watch(
  () => props.terminalProfileOpen,
  (open) => {
    if (!open) return
    terminalProfileForm.resetForm({
      values: {
        label: props.profileDraft.label,
        executablePath: props.profileDraft.executablePath,
      },
    })
  },
)
watch(
  () => props.profileDraft.label,
  (label) => {
    if (props.terminalProfileOpen) terminalProfileForm.setFieldValue('label', label)
  },
)
watch(
  () => props.profileDraft.executablePath,
  (path) => {
    if (props.terminalProfileOpen) terminalProfileForm.setFieldValue('executablePath', path)
  },
)

const draggedId = ref('')
let lastSwapTarget = ''

function onDragStart(e: DragEvent, id: string) {
  draggedId.value = id
  lastSwapTarget = ''
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', id)
  }
}

function onDragOver(e: DragEvent, targetId: string) {
  e.preventDefault()
  if (!draggedId.value || draggedId.value === targetId || lastSwapTarget === targetId) return
  lastSwapTarget = targetId
  const items = localItems.value
  const fromIdx = items.findIndex((i) => i.id === draggedId.value)
  const toIdx = items.findIndex((i) => i.id === targetId)
  if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return
  const [dragged] = items.splice(fromIdx, 1)
  items.splice(toIdx, 0, dragged)
}

function onDragEnd() {
  if (draggedId.value) {
    const ids = localItems.value.map((i) => i.id)
    const originalIds = draggableAdapters.value.map((i) => i.id)
    if (ids.join(',') !== originalIds.join(',')) {
      emit('reorder', ids)
    }
  }
  draggedId.value = ''
  lastSwapTarget = ''
}

const submitTerminalProfile = terminalProfileForm.handleSubmit((values) => {
  emit('save-profile', {
    ...props.profileDraft,
    label: values.label,
    executablePath: values.executablePath,
  })
})
</script>

<template>
  <section class="grid max-w-[720px] gap-8">
    <template v-if="!terminalProfileOpen">
      <div class="grid gap-1.5 text-sm font-medium text-muted-foreground">
        {{ t('terminal.default') }}
        <Select
          :model-value="preferences.defaultAdapterId"
          @update:model-value="emit('change-default-adapter', String($event))"
        >
          <SelectTrigger><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="adapter in adapters"
              :key="adapter.id"
              :value="adapter.id"
              :disabled="adapter.id !== 'auto' && !adapter.enabled"
            >
              {{ adapter.label }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <TransitionGroup tag="div" name="drag-list" class="grid gap-2">
        <article
          v-for="adapter in localItems"
          :key="adapter.id"
          draggable="true"
          :class="[
            'grid grid-cols-1 items-center gap-3 rounded-lg border border-border bg-card px-6 py-3 text-card-foreground transition-colors hover:bg-accent/60 sm:grid-cols-[18px_minmax(0,1fr)_auto]',
            adapter.id === preferences.defaultAdapterId ? 'border-primary/70 bg-primary/10' : '',
            draggedId === adapter.id ? 'opacity-30 scale-[0.97]' : '',
          ]"
          @dragstart="onDragStart($event, adapter.id)"
          @dragover="onDragOver($event, adapter.id)"
          @dragend="onDragEnd"
        >
          <span
            class="hidden cursor-grab text-base tracking-tighter text-muted-foreground/50 select-none sm:inline active:cursor-grabbing"
            aria-hidden="true"
            >⋮⋮</span
          >
          <div class="min-w-0">
            <strong class="block min-w-0 truncate font-semibold tracking-tight">{{
              adapter.label
            }}</strong>
            <small class="mt-0.5 block min-w-0 truncate text-xs leading-snug text-muted-foreground"
              >{{ availabilityText(adapter)
              }}{{ adapter.message ? ` · ${adapter.message}` : '' }}</small
            >
          </div>
          <div class="flex flex-wrap items-center justify-start gap-1.5 sm:justify-end">
            <Switch
              :model-value="adapter.enabled"
              :disabled="!adapter.installed"
              @update:model-value="(v: boolean) => emit('toggle-adapter', adapter.id, v)"
            />
          </div>
        </article>
      </TransitionGroup>
      <h3 class="text-[0.72rem] font-semibold tracking-[0.06em] text-muted-foreground uppercase">
        {{ t('terminal.customTerminals') }}
      </h3>
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="default" @click="emit('open-profile')">{{ t('terminal.add') }}</Button>
      </div>
      <div class="grid gap-1">
        <article
          v-for="profile in terminalProfiles"
          :key="profile.id"
          class="grid grid-cols-1 items-center gap-3 rounded-lg border border-border bg-card px-6 py-3 text-card-foreground transition-colors hover:bg-accent/60 sm:grid-cols-[minmax(0,1fr)_auto]"
        >
          <div class="min-w-0">
            <strong class="block min-w-0 truncate font-semibold tracking-tight">{{
              profile.label
            }}</strong>
            <small
              class="mt-0.5 block min-w-0 truncate text-xs leading-snug text-muted-foreground"
              >{{ profile.executablePath }}</small
            >
          </div>
          <div class="flex flex-wrap items-center justify-start gap-1.5 sm:justify-end">
            <Button @click="emit('open-profile', profile)">{{ t('common.edit') }}</Button>
            <Button variant="destructive" @click="emit('remove-profile', profile.id)">{{
              t('common.remove')
            }}</Button>
          </div>
        </article>
        <p
          v-if="terminalProfiles.length === 0"
          class="px-4 py-4 text-center text-sm leading-relaxed text-muted-foreground"
        >
          {{ t('terminal.emptyCustom') }}
        </p>
      </div>
    </template>
    <template v-else>
      <form class="grid gap-3.5" @submit.prevent="submitTerminalProfile">
        <div class="grid max-w-[520px] gap-3">
          <FormField v-slot="{ value, handleChange, handleBlur }" name="label">
            <FormItem>
              <FormLabel>{{ t('common.name') }}</FormLabel>
              <FormControl>
                <Input
                  :model-value="value"
                  placeholder="My Terminal"
                  @update:model-value="
                    (next) => {
                      handleChange(next)
                      emit('update-profile-field', 'label', String(next))
                    }
                  "
                  @blur="handleBlur"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ value }" name="executablePath">
            <FormItem>
              <FormLabel>{{ t('terminal.executablePath') }}</FormLabel>
              <FormControl>
                <div
                  class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2"
                  :aria-invalid="!value"
                >
                  <span
                    class="inline-flex h-9 min-w-0 items-center truncate rounded-md border border-input bg-muted px-3 text-sm text-muted-foreground"
                    >{{ value || t('common.notSelected') }}</span
                  >
                  <Button type="button" @click="emit('choose-executable')">{{
                    t('common.choose')
                  }}</Button>
                </div>
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button variant="default" type="submit">{{ t('terminal.save') }}</Button>
          <Button type="button" @click="emit('close-profile')">{{ t('common.cancel') }}</Button>
        </div>
      </form>
    </template>
  </section>
</template>
