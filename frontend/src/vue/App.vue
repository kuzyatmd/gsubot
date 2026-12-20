<!-- @/vue/App.vue -->
<!-- Main view file, like index.html -->
<script setup lang="ts">
import Content from '@/vue/Content.vue'
import UpperBar from '@/vue/UpperBar/UpperBar.vue'

</script>

<template>
  <UpperBar/>
  <Content />
  <!-- <Contacts /> -->
</template>

<style lang="scss">
@use '@/css/main.scss';
@use '@/css/App.scss';
</style>
