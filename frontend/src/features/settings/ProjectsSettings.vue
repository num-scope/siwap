<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PinTopIcon } from '@radix-icons/vue'
import { Button } from '../../components/ui/button'
import type { Project } from '../../domain/types'

const props = defineProps<{
  projects: Project[]
  projectName: (project: Project) => string
}>()

const emit = defineEmits<{
  choose: []
  reorder: [ids: string[]]
  'set-default': [id: string]
  'toggle-pin': [id: string]
  remove: [project: Project]
}>()

const { t } = useI18n({ useScope: 'global' })

const localItems = ref<Project[]>([...props.projects])
watch(
  () => props.projects,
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
    const originalIds = props.projects.map((i) => i.id)
    if (ids.join(',') !== originalIds.join(',')) {
      emit('reorder', ids)
    }
  }
  draggedId.value = ''
  lastSwapTarget = ''
}
</script>

<template>
  <section class="grid max-w-[720px] gap-8">
    <div class="flex flex-wrap items-center gap-2">
      <Button variant="default" @click="emit('choose')">{{
        t('project.chooseLocalFolder')
      }}</Button>
    </div>
    <div class="grid gap-2">
      <article
        v-for="project in localItems"
        :key="project.id"
        draggable="true"
        :class="[
          'grid grid-cols-1 items-center gap-3 rounded-lg border border-border bg-card px-6 py-3 text-card-foreground transition-colors hover:bg-accent/60 sm:grid-cols-[18px_minmax(0,1fr)_auto]',
          project.isDefault ? 'border-primary/70 bg-primary/10' : '',
          draggedId === project.id ? 'opacity-30 scale-[0.97]' : '',
        ]"
        @dragstart="onDragStart($event, project.id)"
        @dragover="onDragOver($event, project.id)"
        @dragend="onDragEnd"
      >
        <span
          class="hidden cursor-grab text-base tracking-tighter text-muted-foreground/50 select-none sm:inline active:cursor-grabbing"
          aria-hidden="true"
          >⋮⋮</span
        >
        <div class="min-w-0">
          <strong class="block min-w-0 truncate font-semibold tracking-tight">{{
            projectName(project)
          }}</strong>
          <small class="mt-0.5 block min-w-0 truncate text-xs leading-snug text-muted-foreground">{{
            project.path
          }}</small>
        </div>
        <div class="flex flex-wrap items-center justify-start gap-1.5 sm:justify-end">
          <Button
            size="icon"
            variant="ghost"
            :title="project.isPinned ? t('project.unpin') : t('project.pin')"
            :aria-label="project.isPinned ? t('project.unpin') : t('project.pin')"
            :aria-pressed="project.isPinned"
            @click="emit('toggle-pin', project.id)"
          >
            <PinTopIcon
              class="size-3.5"
              :class="project.isPinned ? 'text-primary' : 'opacity-50'"
            />
          </Button>
          <Button v-if="!project.isDefault" @click="emit('set-default', project.id)">{{
            t('project.setDefault')
          }}</Button>
          <Button variant="destructive" @click="emit('remove', project)">{{
            t('common.remove')
          }}</Button>
        </div>
      </article>
    </div>
    <p
      v-if="projects.length === 0"
      class="px-4 py-4 text-center text-sm leading-relaxed text-muted-foreground"
    >
      {{ t('project.empty') }}
    </p>
  </section>
</template>
