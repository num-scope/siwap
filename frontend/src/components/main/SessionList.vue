<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChatBubbleIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  PinTopIcon,
  PlusIcon,
} from '@radix-icons/vue'
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from '../ui/context-menu'
import type { Project, Session } from '../../domain/types'
import { cn } from '../../lib/utils'
import { CONVERSATIONS_SCOPE_ID } from '../../domain/projectScope'

const props = defineProps<{
  sessions: Session[]
  projects: Project[]
  selectedSessionId: string
  selectedProjectId: string
  expandedProjectIds: string[]
  projectName: (project: Project) => string
  harnessName: (id: string) => string
  terminalName: (id: string) => string
}>()

const emit = defineEmits<{
  focus: [id: string]
  close: [id: string]
  'clear-sessions': []
  'select-project': [id: string]
  'add-project': []
  'toggle-project-pin': [id: string]
  'update-expanded-projects': [ids: string[]]
}>()

const { t } = useI18n({ useScope: 'global' })
const fallbackGroupId = '__unknown_project'
const expandedProjects = ref(new Set(props.expandedProjectIds ?? []))
watch(
  () => props.expandedProjectIds,
  (ids) => {
    expandedProjects.value = new Set(ids ?? [])
  },
)
type SessionGroup = {
  id: string
  label: string
  sessions: Session[]
  project?: Project
  conversation?: boolean
}
type SessionSection = {
  id: string
  label: string
  groups: SessionGroup[]
  projectSection?: boolean
  conversationSection?: boolean
}

const sessionGroups = computed<SessionGroup[]>(() => {
  const groups = new Map<string, Session[]>()
  for (const session of props.sessions) {
    const groupId = session.projectId || fallbackGroupId
    const sessions = groups.get(groupId) ?? []
    sessions.push(session)
    groups.set(groupId, sessions)
  }

  const conversationGroup: SessionGroup = {
    id: CONVERSATIONS_SCOPE_ID,
    label: t('project.conversations'),
    sessions: groups.get(CONVERSATIONS_SCOPE_ID) ?? [],
    conversation: true,
  }

  const orderedGroups: SessionGroup[] = props.projects
    .filter((project) => project.isPinned)
    .map((project) => ({
      id: project.id,
      label: props.projectName(project),
      sessions: groups.get(project.id) ?? [],
      project,
    }))

  const regularGroups = props.projects
    .filter((project) => !project.isPinned)
    .map((project) => ({
      id: project.id,
      label: props.projectName(project),
      sessions: groups.get(project.id) ?? [],
      project,
    }))

  orderedGroups.push(...regularGroups)

  for (const [id, sessions] of groups) {
    if (
      id === fallbackGroupId ||
      id === CONVERSATIONS_SCOPE_ID ||
      props.projects.some((project) => project.id === id)
    )
      continue
    orderedGroups.push({
      id,
      label: projectLabel(id, sessions),
      sessions,
      project: undefined,
    })
  }

  const unknownSessions = groups.get(fallbackGroupId)
  if (unknownSessions?.length) {
    orderedGroups.push({
      id: fallbackGroupId,
      label: t('project.unknownProject'),
      sessions: unknownSessions,
      project: undefined,
    })
  }

  return [...orderedGroups, conversationGroup]
})

const sessionSections = computed<SessionSection[]>(() => {
  const pinnedGroups = sessionGroups.value.filter((group) => group.project?.isPinned)
  const projectGroups = sessionGroups.value.filter(
    (group) => !group.conversation && !group.project?.isPinned,
  )
  const conversationGroups = sessionGroups.value.filter((group) => group.conversation)
  const sections: SessionSection[] = []
  if (pinnedGroups.length > 0) {
    sections.push({
      id: 'pinned',
      label: t('project.pinned'),
      groups: pinnedGroups,
    })
  }
  sections.push(
    {
      id: 'projects',
      label: t('nav.projects'),
      groups: projectGroups,
      projectSection: true,
    },
    {
      id: 'conversations',
      label: t('project.conversations'),
      groups: conversationGroups,
      conversationSection: true,
    },
  )
  return sections
})

function sessionMeta(session: Session) {
  if (session.status === 'launching') return t('session.statusLaunching')
  if (session.status === 'failed') return session.error || t('session.statusFailed')
  return props.terminalName(session.adapterId)
}

function selectProject(id: string) {
  emit('select-project', id)
}

function isExpanded(id: string) {
  return expandedProjects.value.has(id)
}

function toggleProject(id: string) {
  const next = new Set(expandedProjects.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expandedProjects.value = next
  emit('update-expanded-projects', [...next])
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
  <section class="grid min-h-0 pt-2" :aria-label="t('session.currentSessions')">
    <div
      class="grid min-h-0 content-start gap-4 overflow-y-auto px-4 pt-0.5 pb-3"
      role="listbox"
      :aria-label="t('session.currentSessions')"
    >
      <div
        v-for="(section, sectionIndex) in sessionSections"
        :key="section.id"
        :aria-labelledby="`session-section-${section.id}`"
        :class="[
          'grid min-w-0 content-start gap-1.5',
          sectionIndex > 0 && 'border-t border-border/60 pt-3',
        ]"
      >
        <div
          v-if="!section.conversationSection"
          class="group/project-header flex w-full items-center gap-2 px-2"
        >
          <h2
            :id="`session-section-${section.id}`"
            class="text-sm font-medium text-muted-foreground"
          >
            {{ section.label }}
          </h2>
          <button
            v-if="section.projectSection"
            type="button"
            class="pointer-events-none ml-auto grid size-7 place-items-center rounded-md text-muted-foreground opacity-0 outline-none transition-colors group-hover/project-header:pointer-events-auto group-hover/project-header:opacity-100 hover:bg-accent hover:text-foreground focus-visible:pointer-events-auto focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/40"
            :title="t('project.addEllipsis')"
            :aria-label="t('project.addEllipsis')"
            @click="emit('add-project')"
          >
            <PlusIcon class="size-4" />
          </button>
        </div>
        <div
          v-else-if="section.conversationSection"
          class="group/project-row flex min-w-0 items-center gap-1 rounded-lg"
        >
          <button
            type="button"
            class="flex min-w-0 flex-1 items-center gap-1.5 rounded-lg px-2 py-1.5 text-left text-sm font-medium tracking-tight outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring/40"
            :class="selectedProjectId === CONVERSATIONS_SCOPE_ID && 'bg-accent'"
            :aria-current="selectedProjectId === CONVERSATIONS_SCOPE_ID ? 'page' : undefined"
            @click="selectProject(CONVERSATIONS_SCOPE_ID)"
          >
            <span
              class="grid size-6 shrink-0 place-items-center rounded-md bg-foreground/10 text-muted-foreground"
              aria-hidden="true"
            >
              <ChatBubbleIcon class="size-4" />
            </span>
            <h2
              :id="`session-section-${section.id}`"
              class="min-w-0 truncate text-sm font-medium text-muted-foreground"
            >
              {{ section.label }}
            </h2>
          </button>
          <button
            type="button"
            class="grid size-7 shrink-0 place-items-center rounded-md text-muted-foreground opacity-0 outline-none transition-opacity hover:bg-accent hover:text-foreground group-hover/project-row:opacity-100 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/40"
            :title="
              isExpanded(CONVERSATIONS_SCOPE_ID) ? t('project.collapse') : t('project.expand')
            "
            :aria-label="
              isExpanded(CONVERSATIONS_SCOPE_ID) ? t('project.collapse') : t('project.expand')
            "
            :aria-expanded="isExpanded(CONVERSATIONS_SCOPE_ID)"
            @click="toggleProject(CONVERSATIONS_SCOPE_ID)"
          >
            <ChevronDownIcon v-if="isExpanded(CONVERSATIONS_SCOPE_ID)" class="size-4" />
            <ChevronRightIcon v-else class="size-4" />
          </button>
        </div>
        <div
          v-for="group in section.groups"
          :key="group.id"
          class="grid min-w-0 content-start gap-1.5"
          role="group"
          :aria-label="group.label || t('session.currentSessions')"
        >
          <div
            v-if="group.project"
            class="group/project-row flex min-w-0 items-center gap-1 rounded-lg"
          >
            <button
              type="button"
              class="flex min-w-0 flex-1 items-center gap-1.5 rounded-lg px-2 py-1.5 text-left text-sm font-medium tracking-tight outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring/40"
              :class="group.project.id === selectedProjectId && 'bg-accent'"
              :aria-current="group.project.id === selectedProjectId ? 'page' : undefined"
              @click="selectProject(group.project.id)"
            >
              <span
                class="grid size-6 shrink-0 place-items-center rounded-md bg-foreground/10 text-muted-foreground"
                aria-hidden="true"
              >
                <svg
                  viewBox="0 0 24 24"
                  class="size-4"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.8"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path
                    d="M3.5 6.5A1.5 1.5 0 0 1 5 5h5l2 2h7.5A1.5 1.5 0 0 1 21 8.5v9A1.5 1.5 0 0 1 19.5 19h-14A1.5 1.5 0 0 1 4 17.5z"
                  />
                  <path d="M4 9h17" />
                </svg>
              </span>
              <span class="min-w-0 truncate">{{ group.label }}</span>
            </button>
            <button
              type="button"
              class="grid size-7 shrink-0 place-items-center rounded-md text-muted-foreground opacity-0 outline-none transition-opacity hover:bg-accent hover:text-foreground group-hover/project-row:opacity-100 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/40"
              :title="isExpanded(group.project.id) ? t('project.collapse') : t('project.expand')"
              :aria-label="
                isExpanded(group.project.id) ? t('project.collapse') : t('project.expand')
              "
              :aria-expanded="isExpanded(group.project.id)"
              @click="toggleProject(group.project.id)"
            >
              <ChevronDownIcon v-if="isExpanded(group.project.id)" class="size-4" />
              <ChevronRightIcon v-else class="size-4" />
            </button>
            <button
              type="button"
              class="grid size-7 shrink-0 place-items-center rounded-md text-muted-foreground opacity-0 outline-none transition-opacity group-hover/project-row:opacity-100 hover:bg-accent hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/40"
              :title="group.project.isPinned ? t('project.unpin') : t('project.pin')"
              :aria-label="group.project.isPinned ? t('project.unpin') : t('project.pin')"
              :aria-pressed="group.project.isPinned"
              @click.stop="emit('toggle-project-pin', group.project.id)"
              @keydown.stop
            >
              <PinTopIcon
                class="size-3.5"
                :class="group.project.isPinned ? 'text-primary' : 'opacity-50'"
              />
            </button>
          </div>
          <div
            v-else-if="group.label && !group.conversation"
            class="min-w-0 truncate px-2 py-1.5 text-sm font-semibold tracking-tight text-muted-foreground"
          >
            {{ group.label }}
          </div>
          <div
            v-if="
              (group.project || group.conversation) &&
              isExpanded(group.id) &&
              group.sessions.length === 0
            "
            class="px-10 py-1 text-xs text-muted-foreground/70"
          >
            {{ t('session.emptyProject') }}
          </div>
          <template v-if="(!group.project && !group.conversation) || isExpanded(group.id)">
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
                          session.status === 'failed'
                            ? 'bg-destructive'
                            : 'animate-pulse bg-primary'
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
          </template>
        </div>
      </div>
      <div
        v-if="sessions.length === 0 && projects.length === 0"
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
