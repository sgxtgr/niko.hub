import { defineStore } from 'pinia'
import { ref } from 'vue'

export type TestMode = 'training' | 'simulation'

export const useTestStore = defineStore('test', () => {
  const mode = ref<TestMode>('training')
  const currentIndex = ref<number>(0)
  const answers = ref<Record<string, string>>({})

  function setMode(newMode: TestMode) {
    mode.value = newMode
  }

  function setAnswer(questionId: string, value: string) {
    answers.value[questionId] = value
  }

  return {
    mode,
    currentIndex,
    answers,
    setMode,
    setAnswer
  }
})