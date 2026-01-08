<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { locale } = useI18n()
</script>

<template>
  <div class="page">
    <h1>{{ $t('settings.title') }}</h1>
    <p>{{ $t('settings.description') }}</p>

    <div class="setting-item">
      <label for="language-select">{{ $t('settings.language') }}:</label>
      <select id="language-select" v-model="locale">
        <option value="uk">Українська</option>
        <option value="en">English</option>
      </select>
    </div>
  </div>
</template>

<style scoped>
.page {
  padding: 2rem;
}

.setting-item {
  margin-top: 1rem;
  display: flex;
  align-items: center;
  gap: 1rem;
}

select {
  padding: 0.5rem;
  border-radius: 4px;
  border: 1px solid #ccc;
}
</style>
