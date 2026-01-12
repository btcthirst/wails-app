<template>
  <div class="import-container">
    <n-page-header title="Імпорт файлів" class="header">
      <template #extra>
        <n-button type="primary" :loading="loading" @click="handleImport">
          Імпортувати новий файл
        </n-button>
      </template>
    </n-page-header>

    <n-card :bordered="false" class="table-card" content-style="display: flex; flex-direction: column; flex: 1; min-height: 0;">
      <div class="table-wrapper">
        <n-input
          v-model:value="searchQuery"
          placeholder="Пошук за назвою..."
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue';
import { useRouter } from 'vue-router';
import { NSpace, NPageHeader, NButton, NCard, NDataTable, NTag, NInput, NIcon, useMessage, useDialog } from 'naive-ui';
import { SearchOutline, TrashOutline } from '@vicons/ionicons5';
import type { DataTableColumns } from 'naive-ui';
import { GetImports, ImportFile, ProcessFile, DeleteFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/importservice';
import { ImportedFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/models';

const router = useRouter();
const message = useMessage();
const dialog = useDialog();
const imports = ref<ImportedFile[]>([]);
const loading = ref(false);
const searchQuery = ref('');
const processingId = ref<number | null>(null);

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
        { default: () => (row.processed ? 'Оброблено' : 'Очікує') }
      );
    }
  },
  {
    title: 'Дії',
    key: 'actions',
    width: 150,
    align: 'right',
    resizable: true,
    render(row) {
      if (!row.processed) {
        return h(
          NButton,
          {
            size: 'small',
            type: 'primary',
            ghost: true,
            loading: processingId.value === row.id,
            onClick: () => handleProcess(row.id)
          },
          { default: () => 'Обробити' }
        );
      }
      return h(
        NSpace,
        { justify: 'end' },
        {
          default: () => [
            h(
              NButton,
              {
                size: 'small',
                type: 'info',
                ghost: true,
                onClick: () => handleEdit(row.id)
              },
              { default: () => 'Редагувати' }
            ),
            h(
              NButton,
              {
                size: 'small',
                type: 'error',
                ghost: true,
                onClick: () => handleDelete(row.id)
              },
              {
                default: () => h(NIcon, null, { default: () => h(TrashOutline) })
              }
            )
          ]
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
    console.error('Failed to import file:', error);
    message.error('Помилка при імпорті файлу');
  } finally {
    loading.value = false;
  }
};

const handleProcess = async (id: number) => {
  processingId.value = id;
  try {
    await ProcessFile(id);
    message.success('Файл оброблено успішно');
    await fetchImports();
  } catch (error) {
    console.error('Failed to process file:', error);
    message.error('Помилка при обробці файлу: ' + error);
  } finally {
    processingId.value = null;
  }
};

const handleEdit = (id: number) => {
  router.push({ name: 'FileEditor', params: { id: id.toString() } });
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

.header {
  flex-shrink: 0;
  margin-bottom: 1.5rem;
}

.table-card {
  flex: 1;
  background: rgba(30, 41, 59, 0.7);
  backdrop-filter: blur(10px);
  border-radius: 1rem;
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

:deep(.n-page-header-header__title) {
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  font-weight: 700;
}
</style>
