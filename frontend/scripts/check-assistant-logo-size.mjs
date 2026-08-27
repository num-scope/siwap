#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const frontendRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const logoPath = path.join(frontendRoot, 'src/components/common/AssistantLogo.vue')
const buttonPath = path.join(frontendRoot, 'src/components/ui/button/index.ts')
const launcherPath = path.join(frontendRoot, 'src/components/main/AssistantLauncher.vue')

function templateOf(source) {
  const match = source.match(/<template\b[^>]*>([\s\S]*?)<\/template>/)
  if (!match) throw new Error('missing <template>')
  return match[1]
}

const logoSource = fs.readFileSync(logoPath, 'utf8')
const svgOpen = templateOf(logoSource).match(/<svg\b[^>]*>/)
if (!svgOpen) {
  console.error('assistant logo size check failed: no <svg> in AssistantLogo.vue template')
  process.exit(1)
}

const classAttr = svgOpen[0].match(/\bclass="([^"]*)"/)
if (!classAttr) {
  console.error(
    'assistant logo size check failed: <svg> has no class; Button [&_svg:not([class*=size-])]:size-4 would apply',
  )
  process.exit(1)
}

const svgClass = classAttr[1]
// CSS [class*='size-'] (from shadcn Button) matches a substring in the class attribute
const optedOutOfButtonSize4 = svgClass.includes('size-')
if (!optedOutOfButtonSize4) {
  console.error(
    `assistant logo size check failed: <svg class="${svgClass}"> does not contain "size-", so Button size-4 still applies`,
  )
  process.exit(1)
}

const buttonSource = fs.readFileSync(buttonPath, 'utf8')
const buttonSize4Rule = "[&_svg:not([class*='size-'])]:size-4"
if (!buttonSource.includes(buttonSize4Rule)) {
  console.error(
    `assistant logo size check failed: shipped Button is missing ${buttonSize4Rule}; update the check if Button variants changed`,
  )
  process.exit(1)
}

const launcherSource = fs.readFileSync(launcherPath, 'utf8')
const launcherTemplate = templateOf(launcherSource)
if (!launcherTemplate.includes('<AssistantLogo') || !launcherTemplate.includes('<Button')) {
  console.error(
    'assistant logo size check failed: AssistantLauncher no longer nests AssistantLogo in Button',
  )
  process.exit(1)
}

const distDir = path.join(frontendRoot, 'dist/assets')
if (fs.existsSync(distDir)) {
  const cssFile = fs.readdirSync(distDir).find((name) => name.endsWith('.css'))
  if (cssFile) {
    const css = fs.readFileSync(path.join(distDir, cssFile), 'utf8')
    if (!css.includes('svg:not([class*=size-])') && !css.includes("svg:not([class*='size-'])")) {
      console.error(
        `assistant logo size check failed: compiled CSS ${cssFile} is missing Button svg:not([class*=size-])`,
      )
      process.exit(1)
    }
  }
}

console.log(
  `assistant logo size check: <svg class="${svgClass}"> opts out of Button ${buttonSize4Rule}`,
)
