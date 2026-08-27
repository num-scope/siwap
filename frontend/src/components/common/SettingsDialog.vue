<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Button } from '../ui/button'
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
} from '../ui/sidebar'
import type { SettingsSection, SettingsSectionItem } from '../../domain/settings'

defineProps<{
  visible: boolean
  isSettingsWindow: boolean
  settingsSection: SettingsSection
  settingsSections: readonly SettingsSectionItem[]
}>()

const emit = defineEmits<{
  'update:settings-section': [section: SettingsSection]
  close: []
}>()

const { t } = useI18n({ useScope: 'global' })
</script>

<template>
  <section
    v-if="visible"
    class="flex bg-background"
    :class="isSettingsWindow ? 'static h-screen w-screen' : 'fixed inset-0 z-50'"
    :role="isSettingsWindow ? undefined : 'dialog'"
    :aria-modal="isSettingsWindow ? undefined : 'true'"
    :aria-label="t('settings.title')"
  >
    <SidebarProvider class="h-full min-h-0 w-full">
      <Sidebar collapsible="none">
        <SidebarContent>
          <SidebarGroup>
            <SidebarGroupContent>
              <SidebarMenu>
                <SidebarMenuItem v-for="item in settingsSections" :key="item.id">
                  <SidebarMenuButton
                    size="lg"
                    :is-active="settingsSection === item.id"
                    @click="emit('update:settings-section', item.id)"
                  >
                    {{ t(item.label) }}
                  </SidebarMenuButton>
                </SidebarMenuItem>
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        </SidebarContent>
      </Sidebar>
      <SidebarInset class="grid min-w-0 grid-rows-[minmax(0,1fr)_auto]">
        <section class="min-w-0 overflow-y-auto p-7 sm:p-8">
          <slot />
        </section>
        <footer
          class="flex justify-end gap-2 border-t border-border bg-background px-6 py-3 sm:px-8"
        >
          <Button variant="default" @click="emit('close')">{{ t('common.done') }}</Button>
        </footer>
      </SidebarInset>
    </SidebarProvider>
  </section>
</template>
