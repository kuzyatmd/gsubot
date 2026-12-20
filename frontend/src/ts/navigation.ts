// @/ts/navigation.ts
import { defineStore } from 'pinia'
import { ref } from 'vue'

export type PageKey = 'schedule' | 'settings' | 'info'

export const useNavigationStore = defineStore('navigation', () => {
  const activePage = ref<PageKey>('schedule')

  function setPage(page: PageKey) {
    activePage.value = page
  }

  return { activePage, setPage }
})