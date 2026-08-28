<script setup lang="ts">
import MainContextStack from '../components/main/MainContextStack.vue'
import AssistantLauncher from '../components/main/AssistantLauncher.vue'
import SessionList from '../components/main/SessionList.vue'
import type {
  Harness,
  Preferences,
  Project,
  Session,
  TerminalAdapter,
  Worktree,
} from '../domain/types'

defineProps<{
  preferences: Preferences
  projects: Project[]
  selectedProject?: Project
  selectedWorktreePath: string
  currentWorktrees: Worktree[]
  launchableAdapters: TerminalAdapter[]
  enabledHarnesses: Harness[]
  displayedSessions: Session[]
  selectedSessionId: string
  selectedProjectId: string
  expandedProjectIds: string[]
  projectName: (project: Project) => string
  harnessName: (id: string) => string
  terminalName: (id: string) => string
}>()

const emit = defineEmits<{
  'select-project': [id: string]
  'add-project': []
  'update:selected-worktree-path': [path: string]
  'add-worktree': []
  'change-default-adapter': [id: string]
  'launch-assistant': [harness: Harness]
  'open-settings-ai': []
  'focus-session': [id: string]
  'close-session': [id: string]
  'clear-sessions': []
  'toggle-project-pin': [id: string]
  'update-expanded-projects': [ids: string[]]
}>()
</script>

<template>
  <MainContextStack
    :preferences="preferences"
    :selected-project="selectedProject"
    :selected-worktree-path="selectedWorktreePath"
    :current-worktrees="currentWorktrees"
    :launchable-adapters="launchableAdapters"
    @update:selected-worktree-path="emit('update:selected-worktree-path', $event)"
    @add-worktree="emit('add-worktree')"
    @change-default-adapter="emit('change-default-adapter', $event)"
  />

  <AssistantLauncher
    :enabled-harnesses="enabledHarnesses"
    @launch="emit('launch-assistant', $event)"
    @open-settings-ai="emit('open-settings-ai')"
  />

  <SessionList
    :sessions="displayedSessions"
    :projects="projects"
    :selected-session-id="selectedSessionId"
    :selected-project-id="selectedProjectId"
    :expanded-project-ids="expandedProjectIds"
    :project-name="projectName"
    :harness-name="harnessName"
    :terminal-name="terminalName"
    @focus="emit('focus-session', $event)"
    @close="emit('close-session', $event)"
    @clear-sessions="emit('clear-sessions')"
    @select-project="emit('select-project', $event)"
    @add-project="emit('add-project')"
    @toggle-project-pin="emit('toggle-project-pin', $event)"
    @update-expanded-projects="emit('update-expanded-projects', $event)"
  />
</template>
