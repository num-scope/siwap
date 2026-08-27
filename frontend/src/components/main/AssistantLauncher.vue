<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AssistantLogo from '../common/AssistantLogo.vue'
import { Button } from '../ui/button'
import type { Harness } from '../../domain/types'

defineProps<{
  enabledHarnesses: Harness[]
}>()

const emit = defineEmits<{
  launch: [harness: Harness]
  'open-settings-ai': []
}>()

const { t } = useI18n({ useScope: 'global' })
</script>

<template>
  <section class="px-6 py-2 pb-3" aria-labelledby="ai-title">
    <div class="mb-2 flex items-center justify-between gap-2 px-0.5">
      <h2
        id="ai-title"
        class="text-[0.72rem] font-semibold tracking-[0.06em] text-muted-foreground uppercase"
      >
        AI
      </h2>
    </div>
    <div class="grid grid-cols-[repeat(auto-fill,39px)] justify-start gap-2" role="list">
      <Button
        v-for="harness in enabledHarnesses"
        :key="harness.id"
        variant="ghost"
        class="size-[39px] p-0 transition-transform hover:-translate-y-px active:translate-y-0 active:scale-95"
        :title="harness.label"
        :aria-label="harness.label"
        :style="{ '--assistant-color': harness.tint }"
        role="listitem"
        @click="emit('launch', harness)"
      >
        <AssistantLogo :harness="harness" />
      </Button>
    </div>
    <Button
      v-if="enabledHarnesses.length === 0"
      class="mt-2 w-full"
      @click="emit('open-settings-ai')"
      >{{ t('ai.enableAssistants') }}</Button
    >
  </section>
</template>
