<template>
  <div class="editor-container">
    <n-page-header @back="goBack" class="header">
      <template #title>
        <span class="header-title"> {{ t('fileEditor.title') }}: {{ fileName }}</span>
      </template>
      <template #extra>
        <n-button type="primary" :loading="saving" :disabled="!isDirty" @click="saveChanges">
          {{ t('fileEditor.save') }}
        </n-button>
      </template>
    </n-page-header>

    <n-card :bordered="false" class="glass-card editor-card" content-style="display: flex; flex-direction: column; height: 100%; padding: 0;">
      <n-tabs 
        v-if="sheets.length > 0" 
        type="card" 
        v-model:value="currentSheet" 
        @before-leave="handleBeforeLeave"
        class="editor-tabs"
        content-style="flex: 1; display: flex; flex-direction: column; min-height: 0;"
        pane-style="flex: 1; display: flex; flex-direction: column; min-height: 0; padding: 0;"
      >
        <n-tab-pane v-for="sheet in sheets" :key="sheet" :name="sheet" :tab="sheet" class="sheet-pane">
          <div class="table-wrapper">
            <n-data-table
              remote
              virtual-scroll
              flex-height
              :columns="columns"
              :data="rows"
              :loading="loadingSheet"
              :bordered="false"
              :single-line="false"
              :row-key="(row: FileRow) => row.id"
              class="data-table"
            />
          </div>
        </n-tab-pane>
      </n-tabs>
      <div v-else-if="loading" class="loading-state">
        <n-spin size="large" />
        <p>{{ t('fileEditor.loading') }}</p>
      </div>
      <div v-else class="empty-state">
        <n-empty :description="$t('fileEditor.noData')" />
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, h } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { 
  NSpace, NPageHeader, NButton, NCard, NTabs, NTabPane, 
  NDataTable, NSpin, NEmpty, useMessage, useDialog 
} from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import EditableCell from '../components/EditableCell.vue';
import { 
  GetFileSheets, GetSheetRows, UpdateRow, GetImports 
} from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/importservice';
import { FileRow } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/models';
import { useI18n } from 'vue-i18n';

const {t} = useI18n();
interface SheetDTO {
  name: string;
  valid: boolean;
}

const route = useRoute();
const router = useRouter();
const message = useMessage();
const dialog = useDialog();
const fileId = parseInt(route.params.id as string);

const sheets = ref<string[]>([]);
const rows = ref<FileRow[]>([]);
const fileName = ref('');
const loading = ref(true);
const loadingSheet = ref(false);
const saving = ref(false);
const dirtyRows = ref(new Set<number>());
const currentSheet = ref('');

// Helper to convert index to Excel column letter
const getColumnLetter = (index: number): string => {
  let letter = '';
  while (index >= 0) {
    letter = String.fromCharCode((index % 26) + 65) + letter;
    index = Math.floor(index / 26) - 1;
  }
  return letter;
};

const maxCols = computed(() => {
  if (rows.value.length === 0) return 0;
  let max = 0;
  rows.value.forEach(row => {
    const keys = Object.keys(row.data);
    const indices = keys.map(Number).filter(n => !isNaN(n));
    if (indices.length > 0) {
      const rowMax = Math.max(...indices) + 1;
      if (rowMax > max) max = rowMax;
    } else if (keys.length > max) {
      max = keys.length;
    }
  });
  return max;
});

const columns = computed<DataTableColumns<FileRow>>(() => {
  const cols: DataTableColumns<FileRow> = [
    {
      title: '#',
      key: 'row_index',
      width: 60,
      fixed: 'left',
      align: 'center',
      render: (row) => h('span', { class: 'row-index-cell' }, row.row_index + 1)
    }
  ];

  for (let i = 0; i < maxCols.value; i++) {
    const colKey = i.toString();
    cols.push({
      title: getColumnLetter(i),
      key: `data.${colKey}`,
      minWidth: 150,
      resizable: true,
      render(row) {
        return h(EditableCell, {
          value: row.data[colKey] || '',
          onUpdateValue: (v: string) => {
            row.data[colKey] = v;
            markDirty(row);
          }
        });
      }
    });
  }

  return cols;
});

const isDirty = computed(() => dirtyRows.value.size > 0);

const fetchSheetData = async (sheetName: string) => {
  if (!sheetName) return;
  loadingSheet.value = true;
  try {
    const data = await GetSheetRows(fileId, sheetName);
    rows.value = data || [];
    dirtyRows.value.clear();
  } catch (error) {
    console.error('Failed to fetch sheet data:', error);
    message.error('Не вдалося завантажити дані листа');
  } finally {
    loadingSheet.value = false;
  }
};

watch(currentSheet, (newSheet) => {
  fetchSheetData(newSheet);
});

const handleBeforeLeave = (name: string) => {
  if (isDirty.value) {
    return new Promise<boolean>((resolve) => {
      dialog.warning({
        title: 'Незбережені зміни',
        content: 'Ви маєте незбережені зміни на цьому листі. Зберегти їх перед переходом?',
        positiveText: 'Зберегти',
        negativeText: 'Скасувати зміни',
        maskClosable: false,
        onPositiveClick: async () => {
          const success = await saveChanges();
          resolve(success);
        },
        onNegativeClick: () => {
          resolve(true);
        }
      });
    });
  }
  return true;
};

const fetchData = async () => {
  loading.value = true;
  try {
    const [sheetData, imports] = await Promise.all([
      GetFileSheets(fileId),
      GetImports()
    ]);
    
    // Map SheetDTO[] to string[] for the tabs
    if (sheetData) {
      sheets.value = sheetData.map((s: SheetDTO) => s.name);
    } else {
      sheets.value = [];
    }
    
    const currentFile = imports?.find(f => f.id === fileId);
    if (currentFile) {
      fileName.value = currentFile.name;
    }

    if (sheets.value.length > 0) {
      currentSheet.value = sheets.value[0];
    }
  } catch (error) {
    console.error('Failed to fetch data:', error);
    message.error('Не вдалося завантажити список листів');
  } finally {
    loading.value = false;
  }
};

const markDirty = (row: FileRow) => {
  dirtyRows.value.add(row.id);
};

const saveChanges = async (): Promise<boolean> => {
  saving.value = true;
  try {
    const updates = Array.from(dirtyRows.value).map(id => {
      const row = rows.value.find(r => r.id === id);
      if (row) {
        return UpdateRow(id, row.data);
      }
      return Promise.resolve();
    });
    
    await Promise.all(updates);
    dirtyRows.value.clear();
    message.success('Зміни збережено успішно');
    return true;
  } catch (error) {
    console.error('Failed to save changes:', error);
    message.error('Помилка при збереженні: ' + error);
    return false;
  } finally {
    saving.value = false;
  }
};

const goBack = () => {
  if (isDirty.value) {
    dialog.warning({
      title: 'Незбережені зміни',
      content: 'Є незбережені зміни. Ви впевнені, що хочете вийти?',
      positiveText: 'Так',
      negativeText: 'Ні',
      onPositiveClick: () => {
        router.push({ name: 'Import' });
      }
    });
  } else {
    router.push({ name: 'Import' });
  }
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.editor-container {
  padding: 1.5rem;
  height: 100%;
  display: grid;
  grid-template-rows: auto 1fr;
  gap: 1rem;
  box-sizing: border-box;
  overflow: hidden;
}

.header {
  margin: 0;
}

.editor-card {
  height: 100%;
  overflow: hidden;
}

:deep(.n-card__content) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.editor-tabs {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

:deep(.n-tabs-nav) {
  flex-shrink: 0;
  background: rgba(15, 23, 42, 0.3);
  padding: 0.5rem 0.5rem 0 0.5rem;
  border-radius: 0.5rem 0.5rem 0 0;
}

:deep(.n-tabs-content) {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

:deep(.n-tab-pane) {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.table-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 1rem;
}

.data-table {
  flex: 1;
  height: 100%; /* Explicit height for flex-height table */
}

.header-title {
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  font-weight: 700;
}

.loading-state, .empty-state {
  padding: 4rem;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
}

.row-index-cell {
  color: #94a3b8;
  font-weight: 700;
}

:deep(.n-data-table-td) {
  padding: 4px !important;
}

:deep(.n-tabs-nav) {
  background: rgba(15, 23, 42, 0.3);
  padding: 0.5rem;
  border-radius: 0.5rem;
}
</style>
