<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AssistantLogo from '../../components/common/AssistantLogo.vue'
import { Input } from '../../components/ui/input'
import { Switch } from '../../components/ui/switch'
import type { Harness } from '../../domain/types'

const props = defineProps<{
  harnesses: Harness[]
}>()

const emit = defineEmits<{
  save: [harness: Harness]
  reorder: [ids: string[]]
}>()

const { t } = useI18n({ useScope: 'global' })

const localItems = ref<Harness[]>([...props.harnesses])
watch(
  () => props.harnesses,
  (v) => {
    localItems.value = [...v]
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
    const originalIds = props.harnesses.map((i) => i.id)
    if (ids.join(',') !== originalIds.join(',')) {
      emit('reorder', ids)
    }
  }
  draggedId.value = ''
  lastSwapTarget = ''
}

function toggleEnabled(harness: Harness, value: boolean) {
  emit('save', { ...harness, enabled: value })
}
</script>

<template>
  <section class="grid max-w-[720px] gap-8">
    <TransitionGroup tag="div" name="drag-list" class="grid gap-2">
      <article
        v-for="harness in localItems"
        :key="harness.id"
        draggable="true"
        :class="[
          'grid grid-cols-1 items-center gap-3 rounded-lg border border-border bg-card px-6 py-3 text-card-foreground transition-colors hover:bg-accent/60 sm:grid-cols-[18px_36px_minmax(0,1fr)_auto]',
          draggedId === harness.id ? 'opacity-30 scale-[0.97]' : '',
        ]"
        @dragstart="onDragStart($event, harness.id)"
        @dragover="onDragOver($event, harness.id)"
        @dragend="onDragEnd"
      >
        <span
          class="hidden cursor-grab text-base tracking-tighter text-muted-foreground/50 select-none sm:inline active:cursor-grabbing"
          aria-hidden="true"
          >⋮⋮</span
        >
        <AssistantLogo :harness="harness" mini />
        <div class="grid min-w-0 gap-2">
          <strong class="font-semibold tracking-tight">{{ harness.label }}</strong>
          <label class="grid gap-1.5 text-sm font-medium text-muted-foreground"
            >{{ t('common.command') }}
            <Input v-model="harness.command" @change="emit('save', harness)" />
          </label>
        </div>
        <div class="flex flex-wrap items-center justify-start gap-1.5 sm:justify-end">
          <Switch
            :model-value="harness.enabled"
            @update:model-value="(v: boolean) => toggleEnabled(harness, v)"
          />
        </div>
      </article>
    </TransitionGroup>
  </section>
</template>
