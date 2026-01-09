<template>
  <n-space vertical size="large" class="import-container">
    <n-page-header title="Імпорт файлів">
      <template #extra>
        <n-button type="primary" :loading="loading" @click="handleImport">
          Імпортувати новий файл
        </n-button>
      </template>
    </n-page-header>

    <n-card :bordered="false" class="table-card">
      <n-data-table
        :columns="columns"
        :data="imports"
        :loading="loading"
        :bordered="false"
        :single-line="false"
      />
    </n-card>
  </n-space>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue';
import { useRouter } from 'vue-router';
import { NSpace, NPageHeader, NButton, NCard, NDataTable, NTag, useMessage } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { GetImports, ImportFile, ProcessFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/importservice';
import { ImportedFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/models';

const router = useRouter();
const message = useMessage();
const imports = ref<ImportedFile[]>([]);
const loading = ref(false);
const processingId = ref<number | null>(null);

const columns: DataTableColumns<ImportedFile> = [
  { title: 'ID', key: 'id', width: 80 },
  { title: 'Назва', key: 'name' },
  { title: 'Дата', key: 'date', width: 200 },
  {
    title: 'Статус',
    key: 'processed',
    width: 120,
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
        NButton,
        {
          size: 'small',
          type: 'info',
          ghost: true,
          onClick: () => handleEdit(row.id)
        },
        { default: () => 'Редагувати' }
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

onMounted(() => {
  fetchImports();
});
</script>

<style scoped>
.import-container {
  padding: 2rem;
}

.table-card {
  background: rgba(30, 41, 59, 0.7);
  backdrop-filter: blur(10px);
  border-radius: 1rem;
}

:deep(.n-page-header-header__title) {
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  font-weight: 700;
}
</style>
