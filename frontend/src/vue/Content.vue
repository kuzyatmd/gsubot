<!-- @/vue/Content.vue -->
<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useNavigationStore, type PageKey } from '@/ts/navigation'
import Schedule from '@/vue/Pages/Schedule.vue'
import UserSettings from '@/vue/Pages/UserSettings.vue'
import Info from '@/vue/Pages/Info.vue'

const nav = useNavigationStore()

const pages: Record<PageKey, Component> = {
  schedule: Schedule,
  settings: UserSettings,
  info: Info,
}

const currentComponent = computed(() => pages[nav.activePage])
</script>

<template>
  <main id="content">
    <component :is="currentComponent" />
  </main>
</template>

<style lang="scss">
@use '@/css/Content.scss';
</style>