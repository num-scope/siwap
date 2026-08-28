<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  CloseSettingsWindow,
  GetBootstrap,
  GetInitialSettingsSection,
  GetWindowRole,
  ListAllWorktrees,
  ListWorktreeBranches,
  OpenSettingsSection,
  ResetSidebarWindow,
} from '../bindings/siwap/internal/desktop/app'
import { Events } from '@wailsio/runtime'
import { useI18n } from 'vue-i18n'
import ConfirmDialog from './components/common/ConfirmDialog.vue'
import MainWindow from './windows/MainWindow.vue'
import SettingsWindow from './windows/SettingsWindow.vue'
import { settingsSections, type SettingsSection } from './domain/settings'
import type {
  ActionResult,
  Bootstrap,
  Harness,
  Preferences,
  Project,
  Session,
  TerminalAdapter,
  TerminalProfile,
  Worktree,
  WorktreeBranchState,
} from './domain/types'
import {
  emptyProfile,
  fallbackPreferences,
  normalizeHarness,
  normalizePreferences,
} from './domain/defaults'
import { useActionRunner } from './composables/useActionRunner'
import { useAppearance } from './composables/useAppearance'
import { useAssistantActions } from './composables/useAssistantActions'
import { useDisplayFormatters } from './composables/useDisplayFormatters'
import { usePreferencesActions } from './composables/usePreferencesActions'
import { useProjectActions } from './composables/useProjectActions'
import { useSessionActions } from './composables/useSessionActions'
import { useSessionSelection } from './composables/useSessionSelection'
import { useTerminalActions } from './composables/useTerminalActions'
import { useWorktreeActions } from './composables/useWorktreeActions'
import { CONVERSATIONS_SCOPE_ID } from './domain/projectScope'

const preferences = ref<Preferences>({ ...fallbackPreferences })
const harnesses = ref<Harness[]>([])
const projects = ref<Project[]>([])
const terminalProfiles = ref<TerminalProfile[]>([])
const adapters = ref<TerminalAdapter[]>([])
const sessions = ref<Session[]>([])
const worktrees = ref<Worktree[]>([])
const worktreeBranches = ref<string[]>([])
const settingsWorktreeProjectId = ref('')
const selectedWorktreePath = ref('')
const selectedSessionId = ref('')
const settingsOpen = ref(false)
const isSettingsWindow = ref(false)
const settingsSection = ref<SettingsSection>('general')
const branchDraft = ref('')
const baseBranchDraft = ref('')
const worktreePathDraft = ref('')
const worktreeCreateOpen = ref(false)
const terminalProfileOpen = ref(false)
const profileDraft = ref<TerminalProfile>(emptyProfile())
const expandedProjectIds = ref<string[]>([])
const platform = ref('')
const confirmDialog = ref({ open: false, description: '', title: '', confirmLabel: '' })

const { t } = useI18n({ useScope: 'global' })
const { actionMessage, run } = useActionRunner(t)
const { resolvedAppearance } = useAppearance(preferences)

let offSettings: (() => void) | undefined
let offPreferences: (() => void) | undefined
let offProjects: (() => void) | undefined
let offHarnesses: (() => void) | undefined
let offAdapters: (() => void) | undefined
let offTerminalProfiles: (() => void) | undefined
let offSessions: (() => void) | undefined
let offWorktrees: (() => void) | undefined
let preserveSessionSelection: () => void = () => {}
let confirmResolver: ((value: boolean) => void) | undefined
let expandedProjectSave = Promise.resolve()
let expandedProjectSavePending = 0
let expandedProjectRevision = 0

const selectedProject = computed(() =>
  projects.value.find((project) => project.id === preferences.value.selectedProjectId),
)
const selectedProjectId = computed(() => preferences.value.selectedProjectId)
const settingsWorktreeProject = computed(() =>
  projects.value.find((project) => project.id === settingsWorktreeProjectId.value),
)
const currentWorktrees = computed(() =>
  worktrees.value.filter((item) => item.projectId === selectedProjectId.value),
)
const canCreateWorktree = computed(() =>
  Boolean(settingsWorktreeProject.value && worktreeBranches.value.length > 0),
)
const enabledHarnesses = computed(() => harnesses.value.filter((h) => h.enabled))
const launchableAdapters = computed(() =>
  adapters.value.filter((adapter) => adapter.id === 'auto' || adapter.enabled),
)
const displayedSessions = computed(() => sessions.value)
const selectedSession = computed(() =>
  displayedSessions.value.find((session) => session.id === selectedSessionId.value),
)

const { projectName, harnessName, terminalName, terminalDisplayName, availabilityText } =
  useDisplayFormatters({ t, projects, harnesses, adapters, worktrees })

function confirmAction(description: string, title = '', confirmLabel = '') {
  confirmResolver?.(false)
  confirmDialog.value = { open: true, description, title, confirmLabel }
  return new Promise<boolean>((resolve) => {
    confirmResolver = resolve
  })
}

function resolveConfirm(value: boolean) {
  confirmDialog.value.open = false
  confirmResolver?.(value)
  confirmResolver = undefined
}

async function refreshBootstrap() {
  const data = await run('action.refresh', () => GetBootstrap() as unknown as Promise<Bootstrap>)
  if (!data) return
  platform.value = data.platform || ''
  preferences.value = normalizePreferences(data.preferences)
  expandedProjectIds.value = [...preferences.value.expandedProjectIds]
  projects.value = data.projects ?? []
  harnesses.value = (data.harnesses ?? []).map(normalizeHarness)
  terminalProfiles.value = data.terminalProfiles ?? []
  adapters.value = data.adapters ?? []
  sessions.value = data.sessions ?? []
  worktrees.value = data.worktrees ?? []
  if (!preferences.value.selectedProjectId)
    preferences.value.selectedProjectId = CONVERSATIONS_SCOPE_ID
  if (!preferences.value.defaultAdapterId) preferences.value.defaultAdapterId = 'auto'
  await refreshWorktreeBranches()
  preserveSessionSelection()
}

// refreshWorktrees 仅在缺少事件载荷时兜底调用，常规同步以后端推送为准
async function refreshWorktrees() {
  if (projects.value.length === 0) {
    worktrees.value = []
    selectedWorktreePath.value = ''
    return
  }
  worktrees.value = (await ListAllWorktrees()) as unknown as Worktree[]
  reconcileSelectedWorktree()
}

// syncWorktreeList 使用 Go 侧聚合后的列表作为唯一来源，避免前端自行按项目做 IO
function syncWorktreeList(next: Worktree[]) {
  worktrees.value = next || []
  reconcileSelectedWorktree()
}

// reconcileSelectedWorktree 清理已被删除或已切换项目后不可见的 worktree 选择
function reconcileSelectedWorktree() {
  if (!selectedWorktreePath.value) return
  if (currentWorktrees.value.some((item) => item.path === selectedWorktreePath.value)) return
  selectedWorktreePath.value = ''
}

// refreshWorktreeBranches 读取 Go 侧过滤后的分支状态和默认基准分支
async function refreshWorktreeBranches() {
  if (!settingsWorktreeProjectId.value) {
    worktreeBranches.value = []
    baseBranchDraft.value = ''
    return
  }
  const state = await listWorktreeBranches(settingsWorktreeProjectId.value)
  worktreeBranches.value = state.branches
  baseBranchDraft.value = state.defaultBaseBranch
}

// syncProjects 同步项目事件，并在当前设置项目失效时回到未选状态
async function syncProjects(next: Project[]) {
  projects.value = next || []
  if (
    settingsWorktreeProjectId.value &&
    !projects.value.some((project) => project.id === settingsWorktreeProjectId.value)
  ) {
    settingsWorktreeProjectId.value = ''
  }
  await refreshWorktrees()
  await refreshWorktreeBranches()
  preserveSessionSelection()
}

// syncWorktrees 优先消费事件载荷；只有旧事件或兜底场景才重新请求 Go 聚合列表
async function syncWorktrees(next?: Worktree[], refreshBranches = false) {
  if (next) syncWorktreeList(next)
  else await refreshWorktrees()
  if (refreshBranches) await refreshWorktreeBranches()
  preserveSessionSelection()
}

// syncSessions 使用后端已补齐项目名的会话列表刷新选择状态
function syncSessions(next: Session[]) {
  sessions.value = next || []
  preserveSessionSelection()
}

// listWorktreeBranches 返回后端准备好的创建 worktree 分支状态
async function listWorktreeBranches(projectId: string) {
  if (!projectId) return { projectId: '', branches: [], defaultBaseBranch: '' }
  try {
    return (await ListWorktreeBranches(projectId)) as unknown as WorktreeBranchState
  } catch {
    return { projectId, branches: [], defaultBaseBranch: '' }
  }
}

async function changeSettingsWorktreeProject(projectId: string) {
  settingsWorktreeProjectId.value = projectId
  worktreeCreateOpen.value = false
  await refreshWorktreeBranches()
}

const { savePreferences, changePreference, resetPreferences } = usePreferencesActions({
  preferences,
  run,
  t,
  confirm: confirmAction,
})

function updateExpandedProjects(ids: string[]) {
  const nextIds = [...new Set(ids)]
  expandedProjectIds.value = nextIds
  preferences.value.expandedProjectIds = nextIds
  const revision = ++expandedProjectRevision
  expandedProjectSavePending += 1
  expandedProjectSave = expandedProjectSave
    .catch(() => {})
    .then(async () => {
      await savePreferences({ ...preferences.value, expandedProjectIds: nextIds })
      if (revision === expandedProjectRevision) {
        preferences.value.expandedProjectIds = [...expandedProjectIds.value]
      }
    })
    .finally(() => {
      expandedProjectSavePending -= 1
      if (expandedProjectSavePending === 0 && revision === expandedProjectRevision) {
        expandedProjectRevision = 0
      }
    })
    .catch(() => {})
}

const {
  changeDefaultAdapter,
  toggleAdapter,
  updateProfileField,
  openTerminalProfile,
  closeTerminalProfile,
  chooseTerminalExecutable,
  saveProfile,
  removeProfile,
  reorderTerminals,
} = useTerminalActions({
  preferences,
  adapters,
  profileDraft,
  terminalProfileOpen,
  run,
  t,
  savePreferences,
  terminalDisplayName,
  confirm: confirmAction,
})

const { saveAssistant, reorderHarnesses } = useAssistantActions({
  harnesses,
  run,
})

const {
  chooseProjectDirectory,
  selectProject,
  setDefaultProject,
  toggleProjectPin,
  removeProject,
  reorderProjects,
} = useProjectActions({
  preferences,
  projects,
  selectedWorktreePath,
  settingsSection,
  run,
  t,
  preserveSessionSelection: () => preserveSessionSelection(),
  openSettings,
  projectName,
  confirm: confirmAction,
})

async function selectWorktree(item: Worktree) {
  if (item.projectId !== preferences.value.selectedProjectId) {
    await selectProject(item.projectId)
    if (preferences.value.selectedProjectId !== item.projectId) return
  }
  selectedWorktreePath.value = item.isMain ? '' : item.path
}

const { openWorktreeCreate, closeWorktreeCreate, createWorktree, deleteWorktree } =
  useWorktreeActions({
    selectedProject: settingsWorktreeProject,
    selectedWorktreePath,
    branchDraft,
    baseBranchDraft,
    worktreePathDraft,
    worktreeCreateOpen,
    preferences,
    actionMessage,
    run,
    t,
    refreshWorktreeBranches,
    syncWorktrees,
    canCreateWorktree,
    confirm: confirmAction,
  })

async function openWorktreeCreateFromMain() {
  if (!selectedProject.value) {
    actionMessage.value = t('project.selectFirst')
    return
  }
  settingsWorktreeProjectId.value = selectedProjectId.value
  await openWorktreeCreate()
  if (!worktreeCreateOpen.value) return
  settingsSection.value = 'worktrees'
  if (isSettingsWindow.value || !hasWailsRuntime()) {
    settingsOpen.value = true
    return
  }
  await run(
    'action.openSettings',
    () => OpenSettingsSection('worktrees:create') as unknown as Promise<ActionResult>,
  )
}

const { launchHarness, focusSession, closeSession, clearSessions } = useSessionActions({
  selectedProject,
  selectedProjectId,
  selectedWorktreePath,
  selectedSessionId,
  sessions,
  preferences,
  actionMessage,
  run,
  t,
  openSettings,
  preserveSessionSelection: () => preserveSessionSelection(),
})

async function openSettings(section: SettingsSection = settingsSection.value) {
  settingsSection.value = section
  if (!isSettingsWindow.value) {
    await run(
      'action.openSettings',
      () => OpenSettingsSection(section) as unknown as Promise<ActionResult>,
    )
    return
  }
  settingsOpen.value = true
}

function closeSettings() {
  if (isSettingsWindow.value) {
    void CloseSettingsWindow()
    return
  }
  settingsOpen.value = false
}

function hasWailsRuntime() {
  return (
    typeof window !== 'undefined' &&
    Boolean(
      (window as Window & { _wails?: unknown; runtime?: unknown })._wails ||
      (window as Window & { runtime?: unknown }).runtime,
    )
  )
}

async function applySettingsPayload(payload?: string) {
  const [section, action] = (payload || '').split(':')
  if (section && settingsSections.some((item) => item.id === section)) {
    settingsSection.value = section as SettingsSection
  }
  if (section === 'worktrees' && action === 'create') {
    if (!selectedProject.value) return
    settingsWorktreeProjectId.value = selectedProjectId.value
    await refreshWorktreeBranches()
    worktreeCreateOpen.value = true
  }
}

const sessionSelection = useSessionSelection({
  displayedSessions,
  selectedSession,
  selectedSessionId,
  settingsOpen,
  focusSession,
  closeSession,
  closeSettings,
  openSettings,
})
preserveSessionSelection = sessionSelection.preserveSessionSelection

async function initializeApp() {
  const urlParams = new URLSearchParams(window.location.search)
  const urlSection = urlParams.get('section') as SettingsSection | null
  const urlAction = urlParams.get('action')
  const isUrlSettingsWindow = urlParams.get('window') === 'settings'
  if (hasWailsRuntime()) {
    if (isUrlSettingsWindow) {
      isSettingsWindow.value = true
      if (urlSection && settingsSections.some((item) => item.id === urlSection))
        settingsSection.value = urlSection
      if (urlSection === 'worktrees' && urlAction === 'create') worktreeCreateOpen.value = true
    } else {
      const role = await GetWindowRole()
      isSettingsWindow.value = role === 'settings'
      const initialSection = (await GetInitialSettingsSection()) as SettingsSection
      if (settingsSections.some((item) => item.id === initialSection))
        settingsSection.value = initialSection
    }
    if (isSettingsWindow.value) settingsOpen.value = true
  }
  await refreshBootstrap()
  if (worktreeCreateOpen.value && selectedProject.value) {
    settingsWorktreeProjectId.value = selectedProjectId.value
    await refreshWorktreeBranches()
  }
}

onMounted(() => {
  void initializeApp()
  if (hasWailsRuntime()) {
    offSettings = Events.On('ui:open-settings', (event) => {
      void applySettingsPayload(event.data as string | undefined)
      if (isSettingsWindow.value) settingsOpen.value = true
    })
    offPreferences = Events.On('preferences:updated', (event) => {
      const next = normalizePreferences(event.data as Partial<Preferences>)
      if (expandedProjectSavePending > 0) {
        next.expandedProjectIds = [...expandedProjectIds.value]
      } else {
        expandedProjectIds.value = [...next.expandedProjectIds]
      }
      preferences.value = next
    })
    offProjects = Events.On('projects:updated', (event) => {
      void syncProjects((event.data as Project[]) || [])
    })
    offHarnesses = Events.On('harnesses:updated', (event) => {
      harnesses.value = ((event.data as Harness[]) || []).map(normalizeHarness)
    })
    offAdapters = Events.On('adapters:updated', (event) => {
      adapters.value = (event.data as TerminalAdapter[]) || []
    })
    offTerminalProfiles = Events.On('terminalProfiles:updated', (event) => {
      terminalProfiles.value = (event.data as TerminalProfile[]) || []
    })
    offSessions = Events.On('sessions:updated', (event) => {
      syncSessions((event.data as Session[]) || [])
    })
    offWorktrees = Events.On('worktrees:updated', (event) => {
      const next = event.data
      void (Array.isArray(next) ? syncWorktrees(next as Worktree[]) : syncWorktrees())
    })
  }
})

watch(
  () => selectedProjectId.value,
  () => {
    selectedWorktreePath.value = ''
    preserveSessionSelection()
  },
)

watch(settingsSection, (section) => {
  if (section !== 'worktrees') worktreeCreateOpen.value = false
  if (section !== 'terminal') terminalProfileOpen.value = false
})

onBeforeUnmount(() => {
  offSettings?.()
  offPreferences?.()
  offProjects?.()
  offHarnesses?.()
  offAdapters?.()
  offTerminalProfiles?.()
  offSessions?.()
  offWorktrees?.()
  confirmResolver?.(false)
})
</script>

<template>
  <main
    class="grid h-dvh w-screen overflow-hidden"
    :class="isSettingsWindow ? 'grid-rows-1' : 'grid-rows-[auto_auto_minmax(0,1fr)]'"
    :data-appearance="preferences.appearance"
    :data-resolved-appearance="resolvedAppearance"
  >
    <MainWindow
      v-if="!isSettingsWindow"
      :preferences="preferences"
      :projects="projects"
      :selected-project="selectedProject"
      :selected-worktree-path="selectedWorktreePath"
      :current-worktrees="currentWorktrees"
      :launchable-adapters="launchableAdapters"
      :enabled-harnesses="enabledHarnesses"
      :displayed-sessions="displayedSessions"
      :selected-session-id="selectedSessionId"
      :selected-project-id="selectedProjectId"
      :expanded-project-ids="expandedProjectIds"
      :project-name="projectName"
      :harness-name="harnessName"
      :terminal-name="terminalName"
      @select-project="selectProject"
      @add-project="chooseProjectDirectory"
      @update:selected-worktree-path="selectedWorktreePath = $event"
      @add-worktree="openWorktreeCreateFromMain"
      @change-default-adapter="changeDefaultAdapter"
      @launch-assistant="launchHarness"
      @open-settings-ai="openSettings('ai')"
      @focus-session="focusSession"
      @close-session="closeSession"
      @clear-sessions="clearSessions"
      @toggle-project-pin="toggleProjectPin"
      @update-expanded-projects="updateExpandedProjects"
    />

    <SettingsWindow
      :visible="isSettingsWindow || settingsOpen"
      :is-settings-window="isSettingsWindow"
      :settings-section="settingsSection"
      :settings-sections="settingsSections"
      :preferences="preferences"
      :platform="platform"
      :projects="projects"
      :all-worktrees="worktrees"
      :settings-worktree-project-id="settingsWorktreeProjectId"
      :worktree-branches="worktreeBranches"
      :can-create-worktree="canCreateWorktree"
      :selected-worktree-path="selectedWorktreePath"
      :worktree-create-open="worktreeCreateOpen"
      :branch-draft="branchDraft"
      :base-branch-draft="baseBranchDraft"
      :worktree-path-draft="worktreePathDraft"
      :adapters="adapters"
      :terminal-profiles="terminalProfiles"
      :terminal-profile-open="terminalProfileOpen"
      :profile-draft="profileDraft"
      :harnesses="harnesses"
      :project-name="projectName"
      :availability-text="availabilityText"
      @update:settings-section="settingsSection = $event"
      @close="closeSettings"
      @change-preference="changePreference"
      @reset-window="ResetSidebarWindow()"
      @reset-preferences="resetPreferences"
      @choose-project="chooseProjectDirectory"
      @reorder-projects="reorderProjects"
      @reorder-terminals="reorderTerminals"
      @reorder-harnesses="reorderHarnesses"
      @set-default-project="setDefaultProject"
      @toggle-project-pin="toggleProjectPin"
      @remove-project="removeProject"
      @update-settings-worktree-project="changeSettingsWorktreeProject"
      @open-worktree-create="openWorktreeCreate"
      @close-worktree-create="closeWorktreeCreate"
      @create-worktree="createWorktree"
      @delete-worktree="deleteWorktree"
      @select-worktree="selectWorktree"
      @update-branch-draft="branchDraft = $event"
      @update-base-branch-draft="baseBranchDraft = $event"
      @update-worktree-path-draft="worktreePathDraft = $event"
      @change-default-adapter="changeDefaultAdapter"
      @toggle-adapter="toggleAdapter"
      @open-terminal-profile="openTerminalProfile"
      @close-terminal-profile="closeTerminalProfile"
      @choose-terminal-executable="chooseTerminalExecutable"
      @save-terminal-profile="saveProfile"
      @remove-terminal-profile="removeProfile"
      @update-profile-field="updateProfileField"
      @save-assistant="saveAssistant"
    />

    <ConfirmDialog
      :open="confirmDialog.open"
      :title="confirmDialog.title"
      :description="confirmDialog.description"
      :confirm-label="confirmDialog.confirmLabel"
      @confirm="resolveConfirm(true)"
      @cancel="resolveConfirm(false)"
    />
  </main>
</template>
