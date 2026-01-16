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
      
      <n-card :bordered="false" class="glass-card">
        <n-space vertical size="large">
          <div class="setting-item">
            <n-space justify="space-between" align="center" style="width: 100%">
              <n-text strong>{{ t('settings.language') }}</n-text>
              <n-select v-model:value="locale" :options="languageOptions" style="width: 200px" />
            </n-space>
          </div>

          <div class="setting-item">
            <n-space justify="space-between" align="center" style="width: 100%">
              <n-text strong>{{ isDark ? t('settings.darkTheme') : t('settings.lightTheme') }}</n-text>
              <n-switch v-model:value="isDark" />
            </n-space>
          </div>
        </n-space>
      </n-card>
    </n-space>
  </div>
</template>

<style scoped>
.setting-item {
  width: 100%;
}
</style>
