<script setup lang="ts">
import { RouterView, useRoute } from 'vue-router'
import { NConfigProvider, NDialogProvider, NNotificationProvider, NMessageProvider, NLoadingBarProvider } from 'naive-ui'
import Sidebar from './components/Sidebar.vue'
import 'vfonts/Inter.css'
import {  HomeOutline,
  CloudUploadOutline,
  SettingsOutline,
  InformationCircleOutline,
  PeopleOutline
} from '@vicons/ionicons5';
import { computed } from 'vue'
import { currentTheme } from './theme'

const route = useRoute()
const isHome = computed(() => route.name === 'Home')
</script>

<template>
  <n-config-provider :theme="currentTheme">
    <n-loading-bar-provider>
      <n-message-provider>
        <n-notification-provider>
          <n-dialog-provider>
            <div class="app-container">
              <Sidebar />
              <main class="content" :class="{ 'no-scrollbar': isHome }">
                <RouterView />
              </main>
            </div>
          </n-dialog-provider>
        </n-notification-provider>
      </n-message-provider>
    </n-loading-bar-provider>
  </n-config-provider>
</template>

<style>
html, body {
  margin: 0;
  padding: 0;
  height: 100%;
  width: 100%;
  overflow: hidden;
  font-family: 'Inter', sans-serif;
  transition: background-color 0.3s ease;
}

body {
  background-color: #f8fafc;
}

html.dark body {
  background-color: #0f172a;
}
</style>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}

.content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
  transition: background-color 0.3s ease;
  background-color: #f8fafc;
}

html.dark .content {
  background-color: #0f172a;
}

/* Hide scrollbar for Chrome, Safari and Opera */
.no-scrollbar::-webkit-scrollbar {
  display: none;
}

/* Hide scrollbar for IE, Edge and Firefox */
.no-scrollbar {
  -ms-overflow-style: none;  /* IE and Edge */
  scrollbar-width: none;  /* Firefox */
}
</style>
