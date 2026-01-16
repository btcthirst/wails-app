<template>
  <div class="import-container">
    <div class="page-header">
      <h1 class="header-title">{{ t('import.title') }}</h1>
      <n-button type="primary" :loading="loading" @click="handleImport">
        {{ t('import.newFile') }}
      </n-button>
    </div>

    <n-card :bordered="false" class="glass-card table-card" content-style="display: flex; flex-direction: column; flex: 1; min-height: 0;">
      <div class="table-wrapper">
        <n-input
          v-model:value="searchQuery"
          :placeholder="t('searchPlaceholder')"
          clearable
          class="search-input"
        >
          <template #prefix>
            <n-icon>
              <search-outline />
            </n-icon>
          </template>
        </n-input>
        <n-data-table
          :columns="columns"
          :data="filteredImports"
          :loading="loading"
          :bordered="false"
          :single-line="false"
          flex-height
          class="data-table"
        />
      </div>
    </n-card>

    <n-modal v-model:show="showProcessModal" preset="dialog" :title="t('import.selectSheets')">
      <template #header>
        <div>{{ t('import.selectSheets') }}</div>
      </template>
      <div class="modal-content">
        <n-checkbox-group v-model:value="selectedSheets">
          <n-space vertical>
            <n-checkbox 
              v-for="sheet in currentFileSheets" 
              :key="sheet.name" 
              :value="sheet.name" 
              :label="sheet.name" 
              :disabled="!sheet.valid"
            />
          </n-space>
        </n-checkbox-group>
      </div>
      <template #action>
        <n-space justify="end">
          <n-button @click="showProcessModal = false">{{   t('import.cancel') }}</n-button>
          <n-button type="primary" :loading="processing" @click="confirmProcess" :disabled="selectedSheets.length === 0">
            {{ t('import.process') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue';
import { useRouter } from 'vue-router';
import { NSpace, NButton, NCard, NDataTable, NTag, NInput, NIcon, useMessage, useDialog, NDropdown, NModal, NCheckbox, NCheckboxGroup } from 'naive-ui';
import { SearchOutline, TrashOutline, EllipsisVertical } from '@vicons/ionicons5';
import type { DataTableColumns } from 'naive-ui';
import { GetImports, ImportFile, ProcessFile, DeleteFile, GetFileSheets, ProcessFileSheets } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/importservice';
import { ImportedFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/models';
import { useI18n } from 'vue-i18n';
import { parseError } from '../utils/errorHandler';

interface SheetDTO {
  name: string;
  valid: boolean;
}

const { t } = useI18n();
const router = useRouter();
const message = useMessage();
const dialog = useDialog();
const imports = ref<ImportedFile[]>([]);
const loading = ref(false);
const searchQuery = ref('');
const processingId = ref<number | null>(null);
const showProcessModal = ref(false);
const currentFileSheets = ref<SheetDTO[]>([]);
const selectedSheets = ref<string[]>([]);
const currentFileId = ref<number | null>(null);
const processing = ref(false);

const filteredImports = computed(() => {
  if (!searchQuery.value) return imports.value;
  const query = searchQuery.value.toLowerCase();
  return imports.value.filter(item => 
    item.name.toLowerCase().includes(query)
  );
});

const columns: DataTableColumns<ImportedFile> = [
  { title: 'ID', key: 'id', width: 80, resizable: true },
  { title: 'Назва', key: 'name', resizable: true },
  { title: 'Дата', key: 'date', width: 200, resizable: true },
  {
    title: 'Статус',
    key: 'processed',
    width: 120,
    resizable: true,
    render(row) {
      return h(
        NTag,
        {
          type: row.processed ? 'success' : 'warning',
          bordered: false,
          round: true
        },
        { default: () => (row.processed ? t('import.processed') : t('import.pending')) }
      );
    }
  },
  {
    title: 'Дії',
    key: 'actions',
    width: 80,
    align: 'center',
    resizable: false,
    render(row) {
      return h(
        NDropdown,
        {
          trigger: 'click',
          options: [
            {
              label: 'Обробити',
              key: 'process',
              disabled: row.processed,
              show: !row.processed
            },
            {
              label: 'Редагувати',
              key: 'edit'
            },
            {
              label: 'Видалити',
              key: 'delete',
              props: {
                style: { color: '#d03050' }
              }
            }
          ].filter(opt => opt.show !== false),
          onSelect: (key: string) => handleAction(key, row.id)
        },
        {
          default: () => h(
            NButton,
            {
              size: 'small',
              quaternary: true,
              circle: true
            },
            { default: () => h(NIcon, null, { default: () => h(EllipsisVertical) }) }
          )
        }
      );
    }
  }
];

const fetchImports = async () => {
  try {
    const data = await GetImports();
    imports.value = data || [];
  } catch (error) {
    console.error('Failed to fetch imports:', error);
    message.error('Не вдалося завантажити список імпортів');
  }
};

const handleImport = async () => {
  loading.value = true;
  try {
    const result = await ImportFile();
    if (result) {
      message.success('Файл імпортовано успішно');
      await fetchImports();
    }
  } catch (error) {
    const { code, message: errMsg } = parseError(error);
    console.error('Failed to import file:', error);
    if (code === 'VALIDATION_ERROR') {
      message.error('Помилка валідації: ' + errMsg);
    } else {
      message.error('Помилка при імпорті файлу');
    }
  } finally {
    loading.value = false;
  }
};

const handleProcess = async (id: number) => {
  currentFileId.value = id;
  try {
    const sheets = await GetFileSheets(id);
    if (sheets && sheets.length > 0) {
      // Ensure plain objects for better reactivity/access
      const plainSheets = sheets.map((s: any) => ({ 
        name: s.name || s.Name, 
        valid: s.valid !== undefined ? s.valid : s.Valid 
      }));
      currentFileSheets.value = plainSheets;
      
      // Select last valid sheet by default
      const validSheets = plainSheets.filter((s: any) => s.valid);
      if (validSheets.length > 0) {
        selectedSheets.value = [validSheets[validSheets.length - 1].name];
      } else {
        selectedSheets.value = [];
      }
      
      showProcessModal.value = true;
    } else {
      message.warning('У файлі не знайдено листів');
    }
  } catch (error) {
    console.error('Failed to get sheets:', error);
    message.error('Не вдалося отримати список листів');
  }
};

const confirmProcess = async () => {
  if (!currentFileId.value || selectedSheets.value.length === 0) return;
  
  processing.value = true;
  processingId.value = currentFileId.value; // For table loading indicator if needed
  
  try {
    await ProcessFileSheets(currentFileId.value, selectedSheets.value);
    message.success('Файл оброблено успішно');
    showProcessModal.value = false;
    await fetchImports();
  } catch (error) {
    console.error('Failed to process file:', error);
    message.error('Помилка при обробці файлу: ' + error);
  } finally {
    processing.value = false;
    processingId.value = null;
    currentFileId.value = null;
  }
};

const handleEdit = (id: number) => {
  router.push({ name: 'FileEditor', params: { id: id.toString() } });
};

const handleAction = (key: string, id: number) => {
  switch (key) {
    case 'process':
      handleProcess(id);
      break;
    case 'edit':
      handleEdit(id);
      break;
    case 'delete':
      handleDelete(id);
      break;
  }
};

const handleDelete = (id: number) => {
  dialog.warning({
    title: 'Видалення файлу',
    content: 'Ви впевнені, що хочете видалити цей файл та всі пов\'язані дані?',
    positiveText: 'Видалити',
    negativeText: 'Скасувати',
    onPositiveClick: async () => {
      try {
        await DeleteFile(id);
        message.success('Файл видалено');
        await fetchImports();
      } catch (error) {
        console.error('Failed to delete file:', error);
        message.error('Помилка при видаленні файлу');
      }
    }
  });
};

onMounted(() => {
  fetchImports();
});
</script>

<style scoped>
.import-container {
  padding: 2rem;
  height: 100%;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  flex-shrink: 0;
}

.table-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

:deep(.n-card__content) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

.table-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  overflow: hidden;
  min-height: 0;
}

.data-table {
  flex: 1;
  height: 100%;
}

.search-input {
  max-width: 400px;
}


</style>
