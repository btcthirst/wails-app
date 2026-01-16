<template>
  <div class="page">
    <h1 class="header-title">{{ $t('about.title') }}</h1>
    <n-card :bordered="false" class="glass-card">
      <p>{{ $t('about.version') }}</p>
      <p>{{ $t('about.description') }}</p>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { NCard } from 'naive-ui'
</script>

<style scoped>
/* Page-specific styles here if needed */
</style>
