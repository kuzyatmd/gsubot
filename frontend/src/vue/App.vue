<!-- Main view file, like index.html -->
<script setup lang="ts">
import Content from '@/vue/Content.vue'
import Bar     from '@/vue/Bar.vue'
import HelloWorld from '@/vue/HelloWorld.vue'

</script>

<template>
  <UpperBar/>
  <Content />
  <Contacts />
</template>

<style lang="sass">
@use '@/css/theme.scss';
</style>
