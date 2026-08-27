#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const CATALOG_CLASSES = [
  'session-row',
  'native-row',
  'form-grid',
  'control-field',
  'field-label',
  'settings-page-layout',
  'assistant-grid-layout',
  'session-layout',
  'toggle-list',
  'path-picker',
  'app-frame',
  'settings-frame',
  'section-heading-layout',
  'section-heading',
  'context-stack-layout',
  'context-stack',
  'launcher-layout',
  'launcher-section',
  'assistant-grid',
  'assistant-tile',
  'assistant-logo',
  'assistant-mini',
  'empty-action',
  'session-heading-layout',
  'session-list-layout',
  'session-project-group',
  'session-project-title',
  'session-main',
  'session-title-line',
  'session-empty-card',
  'session-section',
  'session-list',
  'settings-empty',
  'settings-dialog',
  'settings-sidebar-provider',
  'settings-sidebar',
  'settings-inset',
  'settings-pane-layout',
  'settings-pane',
  'settings-footer-layout',
  'settings-footer',
  'settings-page',
  'settings-form',
  'worktree-create-form',
  'terminal-profile-form',
  'settings-actions',
  'native-list',
  'drag-handle',
  'row-actions-layout',
  'row-actions',
  'ai-row-content',
  'ai-row-name',
  'assistant-config',
  'settings-window-host',
  'app-shell',
  'project-item',
]

const frontendRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const srcRoot = path.join(frontendRoot, 'src')
const stylePath = path.join(srcRoot, 'style.css')

function tokenPattern(name) {
  return new RegExp(`(?<![A-Za-z0-9_-])${name.replace(/-/g, '\\-')}(?![A-Za-z0-9_-])`, 'g')
}

function cssClassPattern(name) {
  return new RegExp(`\\.${name.replace(/-/g, '\\-')}(?![A-Za-z0-9_-])`, 'g')
}

function walkVueFiles(dir, acc = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      if (entry.name === 'ui' && path.basename(dir) === 'components') continue
      walkVueFiles(full, acc)
      continue
    }
    if (entry.name.endsWith('.vue')) acc.push(full)
  }
  return acc
}

function templateSections(source) {
  const sections = []
  const re = /<template\b[^>]*>([\s\S]*?)<\/template>/g
  let match
  while ((match = re.exec(source))) {
    sections.push({ text: match[1], offset: match.index + match[0].indexOf(match[1]) })
  }
  return sections
}

function lineNumber(source, index) {
  return source.slice(0, index).split('\n').length
}

const hits = []

const styleSource = fs.readFileSync(stylePath, 'utf8')
for (const name of CATALOG_CLASSES) {
  const re = cssClassPattern(name)
  let match
  while ((match = re.exec(styleSource))) {
    hits.push({
      file: path.relative(frontendRoot, stylePath),
      line: lineNumber(styleSource, match.index),
      name,
      kind: 'css-rule',
      snippet: styleSource.split('\n')[lineNumber(styleSource, match.index) - 1].trim(),
    })
  }
}

for (const file of walkVueFiles(srcRoot)) {
  const source = fs.readFileSync(file, 'utf8')
  const rel = path.relative(frontendRoot, file)
  for (const section of templateSections(source)) {
    for (const name of CATALOG_CLASSES) {
      const re = tokenPattern(name)
      let match
      while ((match = re.exec(section.text))) {
        const absIndex = section.offset + match.index
        hits.push({
          file: rel,
          line: lineNumber(source, absIndex),
          name,
          kind: 'vue-class',
          snippet: source.split('\n')[lineNumber(source, absIndex) - 1].trim(),
        })
      }
    }
  }
}

if (hits.length > 0) {
  console.error(`catalog check failed: ${hits.length} remaining catalog hit(s)`)
  for (const hit of hits) {
    console.error(`${hit.file}:${hit.line} [${hit.kind}] ${hit.name} :: ${hit.snippet}`)
  }
  process.exit(1)
}

console.log('catalog check: 0 remaining catalog hits')
