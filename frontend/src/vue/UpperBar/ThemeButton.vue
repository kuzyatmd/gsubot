<!-- @/vue/Upperbar/ThemeButton.vue -->
<script setup lang="ts">
import SunIcon from '@/svg/sun.svg'
import MoonIcon from '@/svg/moon.svg'
import { useTheme } from '@/ts/themes/themeButton.ts'

const { theme, toggleTheme } = useTheme()
</script>

<template>
  <button
    type="button"
    class="theme-toggle"
    :aria-label="theme === 'dark' ? 'Включить светлую тему' : 'Включить темную тему'"
    @click="toggleTheme"
  >
    <SunIcon v-if="theme === 'dark'" />
    <MoonIcon v-else />
  </button>
</template>

<style lang="scss" scoped>
@use '@/css/UpperBar/ThemeButton.scss';
</style>