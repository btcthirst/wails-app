<template>
  <n-layout-sider
    bordered
    collapse-mode="width"
    :collapsed-width="64"
    :width="240"
    :collapsed="collapsed"
    show-trigger
    @collapse="collapsed = true"
    @expand="collapsed = false"
    class="sidebar"
  >
    <div class="logo-container">
      <h2 v-if="!collapsed" class="logo-text">OSBB</h2>
      <div v-else class="logo-icon">O</div>
    </div>
    <n-menu
      v-model:value="activeKey"
      :collapsed="collapsed"
      :collapsed-width="64"
      :collapsed-icon-size="22"
      :options="menuOptions"
    />
  </n-layout-sider>
</template>

<script setup lang="ts">
import { ref, h, Component, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import { NLayoutSider, NMenu } from 'naive-ui';
import type { MenuOption } from 'naive-ui';
import { useI18n } from 'vue-i18n';
import {
  HomeOutline,
  CloudUploadOutline,
  SettingsOutline,
  InformationCircleOutline,
  PeopleOutline
} from '@vicons/ionicons5';
import { NIcon } from 'naive-ui';

const { t } = useI18n();
const route = useRoute();
const collapsed = ref(false);
const activeKey = ref<string>(route.name as string || 'Home');

function renderIcon(icon: Component) {
  return () => h(NIcon, null, { default: () => h(icon) });
}

const menuOptions: MenuOption[] = [
  {
    label: () => h(RouterLink, { to: { name: 'Home' } }, { default: () => t('nav.home') }),
    key: 'Home',
    icon: renderIcon(HomeOutline)
  },
  {
    label: () => h(RouterLink, { to: { name: 'Import' } }, { default: () => t('nav.import') }),
    key: 'Import',
    icon: renderIcon(CloudUploadOutline)
  },
  {
    label: () => h(RouterLink, { to: { name: 'Owners' } }, { default: () => 'Власники' }),
    key: 'Owners',
    icon: renderIcon(PeopleOutline)
  },
  {
    label: () => h(RouterLink, { to: { name: 'Settings' } }, { default: () => t('nav.settings') }),
    key: 'Settings',
    icon: renderIcon(SettingsOutline)
  },
  {
    label: () => h(RouterLink, { to: { name: 'About' } }, { default: () => t('nav.about') }),
    key: 'About',
    icon: renderIcon(InformationCircleOutline)
  }
];

watch(
  () => route.name,
  (newName) => {
    if (newName) activeKey.value = newName as string;
  }
);
</script>

<style scoped>
.sidebar {
  height: 100vh;
  transition: background-color 0.3s ease;
}

.logo-container {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 20px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

html.dark .logo-container {
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.logo-text {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 800;
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.logo-icon {
  font-size: 1.5rem;
  font-weight: 800;
  color: #60a5fa;
}

:deep(.n-menu-item-content-header) {
  font-weight: 500;
}
</style>
