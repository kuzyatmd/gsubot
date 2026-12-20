// @/ts/themes/themeButton.ts
import { ref } from 'vue'

export type Theme = 'dark' | 'light'

const STORAGE_KEY = 'app-theme'

// Глобальное реактивное состояние, общее для всех компонентов
const currentTheme = ref<Theme>('dark')

// Применяем тему к DOM и сохраняем в localStorage
function applyTheme(theme: Theme) {
  currentTheme.value = theme
  document.documentElement.setAttribute('data-theme', theme)
  localStorage.setItem(STORAGE_KEY, theme)
}

// Инициализация при запуске приложения
const savedTheme = localStorage.getItem(STORAGE_KEY) as Theme | null
if (savedTheme === 'dark' || savedTheme === 'light') {
  applyTheme(savedTheme)
} else {
  applyTheme('dark')
}

export function useTheme() {
  function toggleTheme() {
    applyTheme(currentTheme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    theme: currentTheme,
    toggleTheme,
  }
}