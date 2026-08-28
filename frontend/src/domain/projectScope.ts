export const ALL_PROJECTS_SCOPE_ID = '__all_projects'
export const CONVERSATIONS_SCOPE_ID = '__conversations'

export function isAllProjectsScope(id?: string) {
  return id === ALL_PROJECTS_SCOPE_ID
}
