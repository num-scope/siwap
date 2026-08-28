import type { Ref } from 'vue'
import {
  ChooseProjectDirectory,
  RemoveProject,
  ReorderProjects,
  SelectProject,
  SetDefaultProject,
  ToggleProjectPin,
} from '../../bindings/siwap/internal/desktop/app'
import type { Preferences, Project } from '../domain/types'
import type { SettingsSection } from '../domain/settings'
import { CONVERSATIONS_SCOPE_ID } from '../domain/projectScope'

type Run = <T>(label: string, fn: () => Promise<T>) => Promise<T | undefined>
type Translate = (key: string, named?: Record<string, unknown>) => string
type Confirm = (description: string) => Promise<boolean>

/** useProjectActions 封装项目选择、默认项目、排序和删除等用户操作 */
export function useProjectActions(options: {
  preferences: Ref<Preferences>
  projects: Ref<Project[]>
  selectedWorktreePath: Ref<string>
  settingsSection: Ref<SettingsSection>
  run: Run
  t: Translate
  preserveSessionSelection: () => void
  openSettings: (section?: SettingsSection) => Promise<void>
  projectName: (project: Project) => string
  confirm: Confirm
}) {
  const {
    preferences,
    projects,
    selectedWorktreePath,
    settingsSection,
    run,
    t,
    preserveSessionSelection,
    openSettings,
    projectName,
    confirm,
  } = options

  function removeProjectPrompt(name: string) {
    return t('confirm.removeProject', { name })
  }

  async function chooseProjectDirectory() {
    const created = await run(
      'action.addProject',
      () => ChooseProjectDirectory() as unknown as Promise<Project>,
    )
    if (!created) return
    const selected = await run(
      'action.switchProject',
      () => SelectProject(created.id) as unknown as Promise<Project>,
    )
    if (selected) preferences.value.selectedProjectId = selected.id
    settingsSection.value = 'projects'
  }

  async function selectProject(id: string) {
    if (id === '__settings') {
      void openSettings('projects')
      return
    }
    const previousId = preferences.value.selectedProjectId
    // 更新本地上下文后再请求后端，避免展开状态保存请求带回旧项目
    preferences.value.selectedProjectId = id
    const selected = await run(
      'action.switchProject',
      () => SelectProject(id) as unknown as Promise<Project>,
    )
    if (id === CONVERSATIONS_SCOPE_ID) {
      preferences.value.selectedProjectId = CONVERSATIONS_SCOPE_ID
    } else {
      if (!selected) {
        preferences.value.selectedProjectId = previousId
        return
      }
      preferences.value.selectedProjectId = selected.id
    }
    // 项目切换后只重置工作树上下文，会话列表保持全局可见
    selectedWorktreePath.value = ''
    preserveSessionSelection()
  }

  async function setDefaultProject(id: string) {
    await run(
      'action.setDefaultProject',
      () => SetDefaultProject(id) as unknown as Promise<Project>,
    )
  }

  async function toggleProjectPin(id: string) {
    const updated = await run(
      'action.toggleProjectPin',
      () => ToggleProjectPin(id) as unknown as Promise<Project>,
    )
    if (updated) {
      projects.value = projects.value.map((project) =>
        project.id === updated.id ? { ...project, isPinned: updated.isPinned } : project,
      )
    }
  }

  async function removeProject(project: Project) {
    if (!(await confirm(removeProjectPrompt(projectName(project))))) return
    await run('action.removeProject', () => RemoveProject(project.id))
    if (preferences.value.selectedProjectId === project.id) {
      selectedWorktreePath.value = ''
    }
  }

  async function reorderProjects(ids: string[]) {
    const updated = await run(
      'action.reorderProjects',
      () => ReorderProjects(ids) as unknown as Promise<Project[]>,
    )
    if (updated) projects.value = updated
  }

  return {
    chooseProjectDirectory,
    selectProject,
    setDefaultProject,
    toggleProjectPin,
    removeProject,
    reorderProjects,
  }
}
