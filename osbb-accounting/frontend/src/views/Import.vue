<template>
  <div class="import-container">
    <header class="page-header">
      <h1>Імпорт файлів</h1>
      <button @click="handleImport" class="btn-primary" :disabled="loading">
        <span v-if="loading">Завантаження...</span>
        <span v-else>Імпортувати новий файл</span>
      </button>
    </header>

    <div class="table-container">
      <table v-if="imports.length > 0">
        <thead>
          <tr>
            <th>ID</th>
            <th>Назва</th>
            <th>Дата</th>
            <th>Статус</th>
            <th>Дії</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in imports" :key="item.id">
            <td>{{ item.id }}</td>
            <td>{{ item.name }}</td>
            <td>{{ item.date }}</td>
            <td>
              <span :class="['status-badge', item.processed ? 'status-processed' : 'status-pending']">
                {{ item.processed ? 'Оброблено' : 'Очікує' }}
              </span>
            </td>
            <td class="actions-cell">
              <button v-if="!item.processed" @click="handleProcess(item.id)" class="btn-action" :disabled="processingId === item.id">
                {{ processingId === item.id ? 'Обробка...' : 'Обробити' }}
              </button>
              <button v-else @click="handleEdit(item.id)" class="btn-action">
                Редагувати
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty-state">
        <p>Файли ще не імпортовані.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { GetImports, ImportFile, ProcessFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/importservice';
import { ImportedFile } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/models';

const router = useRouter();
const imports = ref<ImportedFile[]>([]);
const loading = ref(false);
const processingId = ref<number | null>(null);

const fetchImports = async () => {
  try {
    const data = await GetImports();
    imports.value = data || [];
  } catch (error) {
    console.error('Failed to fetch imports:', error);
  }
};

const handleImport = async () => {
  loading.value = true;
  try {
    const result = await ImportFile();
    if (result) {
      await fetchImports();
    }
  } catch (error) {
    console.error('Failed to import file:', error);
  } finally {
    loading.value = false;
  }
};

const handleProcess = async (id: number) => {
  processingId.value = id;
  try {
    await ProcessFile(id);
    await fetchImports();
  } catch (error) {
    console.error('Failed to process file:', error);
    alert('Помилка при обробці файлу: ' + error);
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
  color: #e2e8f0;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

h1 {
  font-size: 1.875rem;
  font-weight: 700;
  margin: 0;
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.btn-primary {
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  color: white;
  border: none;
  padding: 0.75rem 1.5rem;
  border-radius: 0.5rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
  filter: brightness(1.1);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-action {
  background: rgba(59, 130, 246, 0.1);
  color: #60a5fa;
  border: 1px solid rgba(59, 130, 246, 0.2);
  padding: 0.5rem 1rem;
  border-radius: 0.375rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-action:hover:not(:disabled) {
  background: rgba(59, 130, 246, 0.2);
  border-color: rgba(59, 130, 246, 0.4);
}

.btn-action:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.table-container {
  background: rgba(30, 41, 59, 0.7);
  backdrop-filter: blur(10px);
  border-radius: 1rem;
  border: 1px solid rgba(255, 255, 255, 0.1);
  overflow: hidden;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}

th {
  background: rgba(15, 23, 42, 0.5);
  padding: 1rem;
  font-weight: 600;
  color: #94a3b8;
  text-transform: uppercase;
  font-size: 0.75rem;
  letter-spacing: 0.05em;
}

td {
  padding: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.05);
}

tr:hover {
  background: rgba(255, 255, 255, 0.02);
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 9999px;
  font-size: 0.75rem;
  font-weight: 600;
}

.status-pending {
  background: rgba(245, 158, 11, 0.1);
  color: #fbbf24;
  border: 1px solid rgba(245, 158, 11, 0.2);
}

.status-processed {
  background: rgba(16, 185, 129, 0.1);
  color: #34d399;
  border: 1px solid rgba(16, 185, 129, 0.2);
}

.actions-cell {
  text-align: right;
}

.empty-state {
  padding: 4rem;
  text-align: center;
  color: #64748b;
}
</style>
