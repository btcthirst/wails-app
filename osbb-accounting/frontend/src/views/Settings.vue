<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { NSpace, NCard, NSwitch, NSelect, NText } from 'naive-ui'
import { isDark } from '../theme'

const { locale, t } = useI18n()

const languageOptions = [
  { label: 'Українська', value: 'uk' },
  { label: 'English', value: 'en' }
]
</script>

<template>
  <div class="page">
    <n-space vertical size="large">
      <h1 class="header-title">{{ t('settings.title') }}</h1>
      
      <n-card :bordered="false" class="settings-card">
        <n-space vertical size="large">
          <div class="setting-item">
            <n-space justify="space-between" align="center" style="width: 100%">
              <n-text strong>{{ t('settings.language') }}</n-text>
              <n-select v-model:value="locale" :options="languageOptions" style="width: 200px" />
            </n-space>
          </div>

          <div class="setting-item">
            <n-space justify="space-between" align="center" style="width: 100%">
              <n-text strong>Темна тема</n-text>
              <n-switch v-model:value="isDark" />
            </n-space>
          </div>
        </n-space>
      </n-card>
    </n-space>
  </div>
</template>

<style scoped>
.page {
  padding: 2rem;
  height: 100%;
  overflow-y: auto;
  box-sizing: border-box;
}

.header-title {
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  font-weight: 700;
  margin: 0;
}

.settings-card {
  background: rgba(30, 41, 59, 0.7);
  backdrop-filter: blur(10px);
  border-radius: 1rem;
}

html:not(.dark) .settings-card {
  background: rgba(255, 255, 255, 0.7);
  border: 1px solid #e2e8f0;
}

.setting-item {
  width: 100%;
}
</style>
