import { ref, shallowRef } from 'vue'
import { api } from '../execution.js'

export const scripts = ref([])
export const editor = shallowRef(null)
export const scriptPrefix = '脚本:'

export async function loadScripts() {
  if (api?.Scripts) scripts.value = await api.Scripts()
}

export function openScripts(insert) {
  editor.value = { insert }
}
