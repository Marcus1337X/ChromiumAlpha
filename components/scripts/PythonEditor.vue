<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { EditorState } from '@codemirror/state'
import { EditorView, lineNumbers, keymap, highlightActiveLine } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { bracketMatching, defaultHighlightStyle, indentUnit, syntaxHighlighting } from '@codemirror/language'
import { python } from '@codemirror/lang-python'

const code = defineModel()
const host = ref(null)
let view
onMounted(() => {
  view = new EditorView({
    parent: host.value,
    doc: code.value,
    extensions: [
      python(), history(), lineNumbers(), highlightActiveLine(), bracketMatching(),
      EditorState.tabSize.of(4), indentUnit.of('    '), syntaxHighlighting(defaultHighlightStyle),
      EditorView.contentAttributes.of({ 'aria-label': 'Python 代码' }),
      keymap.of([indentWithTab, ...defaultKeymap, ...historyKeymap]),
      EditorView.updateListener.of(change => {
        if (change.docChanged) code.value = change.state.doc.toString()
      }),
    ],
  })
})
onBeforeUnmount(() => view?.destroy())
</script>

<template><div ref="host" class="python" /></template>

<style scoped>
.python { min-height: 0; overflow: hidden; border: 1px solid var(--control-border); border-radius: 7px; }
.python:focus-within { outline: 2px solid var(--focus); }
:deep(.cm-editor) { height: 100%; }
:deep(.cm-editor.cm-focused) { outline: none; }
:deep(.cm-scroller) { font: var(--ui-heading)/1.65 Consolas, monospace; overflow: auto; }
:deep(.cm-gutters) { background: var(--panel-background); color: var(--text-muted); border-color: var(--divider); }
:deep(.cm-activeLine) { background: #F3F6FA; }
</style>
