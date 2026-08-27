<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from '../ui/context-menu'
import type { Project, Session } from '../../domain/types'
import { cn } from '../../lib/utils'

const props = defineProps<{
  sessions: Session[]
  projects: Project[]
  selectedSessionId: string
  groupByProject: boolean
  projectName: (project: Project) => string
  harnessName: (id: string) => string
  terminalName: (id: string) => string
}>()

const emit = defineEmits<{
  focus: [id: string]
  close: [id: string]
  'clear-sessions': []
}>()

const { t } = useI18n({ useScope: 'global' })
const fallbackGroupId = '__unknown_project'

const sessionGroups = computed(() => {
  if (props.sessions.length === 0) return []

  if (!props.groupByProject) {
    return [{ id: '__all_sessions', label: '', showLabel: false, sessions: props.sessions }]
  }

  const groups = new Map<string, Session[]>()
  for (const session of props.sessions) {
    const groupId = session.projectId || fallbackGroupId
    const sessions = groups.get(groupId) ?? []
    sessions.push(session)
    groups.set(groupId, sessions)
  }

  const orderedGroups = props.projects
    .map((project) => ({
      id: project.id,
      label: props.projectName(project),
      showLabel: true,
      sessions: groups.get(project.id) ?? [],
    }))
    .filter((group) => group.sessions.length > 0)

  for (const [id, sessions] of groups) {
    if (id === fallbackGroupId || props.projects.some((project) => project.id === id)) continue
    orderedGroups.push({
      id,
      label: projectLabel(id, sessions),
      showLabel: true,
      sessions,
    })
  }

  const unknownSessions = groups.get(fallbackGroupId)
  if (unknownSessions?.length) {
    orderedGroups.push({
      id: fallbackGroupId,
      label: t('project.unknownProject'),
      showLabel: true,
      sessions: unknownSessions,
    })
  }

  return orderedGroups
})

function sessionMeta(session: Session) {
  if (session.status === 'launching') return t('session.statusLaunching')
  if (session.status === 'failed') return session.error || t('session.statusFailed')
  return props.terminalName(session.adapterId)
}

function sessionStatusLabel(session: Session) {
  if (session.status === 'launching') return t('session.statusLaunching')
  if (session.status === 'failed') return t('session.statusFailed')
  return ''
}

function projectLabel(projectId: string, sessions: Session[]) {
  if (projectId === fallbackGroupId) return t('project.unknownProject')
  return sessions[0]?.projectName || t('project.unknownProject')
}

function sessionA11yLabel(session: Session, groupLabel: string) {
  const status = sessionStatusLabel(session)
  const baseLabel = `${props.harnessName(session.harnessId)}, ${props.terminalName(session.adapterId)}`
  const withStatus = status ? `${baseLabel}, ${status}` : baseLabel
  return groupLabel ? `${groupLabel}, ${withStatus}` : withStatus
}

function requestClearAll() {
  emit('clear-sessions')
}
</script>

<template>
  <section
    class="grid min-h-0 grid-rows-[auto_minmax(0,1fr)] pt-2"
    aria-labelledby="sessions-title"
  >
    <div class="mb-2 flex items-center justify-between gap-2 px-6">
      <h2
        id="sessions-title"
        class="text-[0.72rem] font-semibold tracking-[0.06em] text-muted-foreground uppercase"
      >
        {{ t('nav.sessions') }}
      </h2>
    </div>
    <div
      class="grid min-h-0 content-start gap-2.5 overflow-y-auto px-4 pt-0.5 pb-3"
      role="listbox"
      :aria-label="t('session.currentSessions')"
    >
      <div
        v-for="group in sessionGroups"
        :key="group.id"
        class="grid min-w-0 content-start gap-1.5"
        role="group"
        :aria-label="group.label || t('session.currentSessions')"
      >
        <div
          v-if="group.showLabel"
          class="min-w-0 truncate px-2 text-[0.72rem] font-semibold tracking-[0.06em] text-muted-foreground"
        >
          {{ group.label }}
        </div>
        <ContextMenu v-for="session in group.sessions" :key="session.id">
          <ContextMenuTrigger as-child>
            <div
              :class="
                cn(
                  'relative grid min-h-[62px] w-full cursor-pointer grid-cols-[minmax(0,1fr)] items-center rounded-lg border border-border/70 bg-card px-3 py-2 text-card-foreground outline-none transition-colors hover:border-ring/50 hover:bg-accent focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/40',
                  session.id === selectedSessionId && 'border-primary/60 bg-primary/10',
                  session.status === 'failed' && 'border-destructive/50',
                )
              "
              role="option"
              tabindex="0"
              :aria-label="sessionA11yLabel(session, group.label)"
              :aria-selected="session.id === selectedSessionId"
              @click="emit('focus', session.id)"
              @keydown.enter="emit('focus', session.id)"
              @keydown.space.prevent="emit('focus', session.id)"
            >
              <span class="grid min-w-0 gap-0.5 text-left">
                <span class="flex min-w-0 items-center gap-1.5">
                  <strong class="min-w-0 truncate font-semibold tracking-tight">{{
                    harnessName(session.harnessId)
                  }}</strong>
                  <span
                    v-if="session.status === 'launching' || session.status === 'failed'"
                    class="size-1.5 shrink-0 rounded-full"
                    :class="
                      session.status === 'failed' ? 'bg-destructive' : 'animate-pulse bg-primary'
                    "
                    aria-hidden="true"
                  />
                </span>
                <small
                  class="min-w-0 truncate text-xs leading-snug"
                  :class="
                    session.status === 'failed' ? 'text-destructive' : 'text-muted-foreground'
                  "
                  >{{ sessionMeta(session) }}</small
                >
              </span>
            </div>
          </ContextMenuTrigger>
          <ContextMenuContent class="w-36">
            <ContextMenuItem variant="destructive" @select="emit('close', session.id)">
              {{ t('common.remove') }}
            </ContextMenuItem>
            <ContextMenuSeparator />
            <ContextMenuItem
              variant="destructive"
              @click="requestClearAll"
              @select="requestClearAll"
            >
              {{ t('session.removeAll') }}
            </ContextMenuItem>
          </ContextMenuContent>
        </ContextMenu>
      </div>
      <div
        v-if="sessions.length === 0"
        class="grid min-h-[130px] content-center place-items-center gap-1.5 rounded-xl border border-dashed border-border bg-card/90 px-5 py-5 text-center text-muted-foreground"
        role="status"
      >
        <span
          class="grid size-9 place-items-center rounded-full bg-foreground/10 text-lg text-foreground"
          aria-hidden="true"
          >⌁</span
        >
        <strong class="font-semibold tracking-tight text-foreground">{{
          t('session.emptyTitle')
        }}</strong>
        <p class="max-w-[210px] text-sm leading-snug">{{ t('session.emptyMain') }}</p>
      </div>
    </div>
  </section>
</template>
