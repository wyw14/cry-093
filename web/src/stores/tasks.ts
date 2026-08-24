import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listMatches } from '../services/api'
export const useTaskStore = defineStore('tasks', () => { const matches = ref<unknown[]>([]); async function loadMatches(id: string) { const result = await listMatches(id); matches.value = result.items ?? [] }; return { matches, loadMatches } })
