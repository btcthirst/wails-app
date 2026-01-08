<template>
  <div class="editor-container">
    <header class="page-header">
      <div class="header-left">
        <button @click="goBack" class="btn-back">← Назад</button>
        <h1>Редагування: {{ fileName }}</h1>
      </div>
      <div class="header-right">
        <button @click="saveChanges" class="btn-primary" :disabled="saving || !isDirty">
          {{ saving ? 'Збереження...' : 'Зберегти зміни' }}
        </button>
      </div>
    </header>

    <div class="editor-content">
      <div v-if="sheets.length > 1" class="tab-bar">
        <button 
          v-for="sheet in sheets" 
          :key="sheet"
          @click="currentSheet = sheet"
          :class="['tab-btn', { active: currentSheet === sheet }]"
        >
          {{ sheet }}
        </button>
      </div>

      <div class="table-wrapper">
        <table v-if="filteredRows.length > 0">
          <thead>
            <tr>
              <th v-for="header in headers" :key="header">{{ header }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in filteredRows" :key="row.id">
              <td v-for="header in headers" :key="header">
                <input 
                  type="text" 
                  v-model="row.data[header]" 
                  @input="markDirty(row)"
                  class="cell-input"
                />
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else-if="loading" class="loading-state">
          Завантаження даних...
        </div>
        <div v-else class="empty-state">
          Дані не знайдені.
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { GetFileRows, UpdateRow, GetImports } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/importservice';
import { FileRow } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/services/models';

const route = useRoute();
const router = useRouter();
const fileId = parseInt(route.params.id as string);

const rows = ref<FileRow[]>([]);
const fileName = ref('');
const loading = ref(true);
const saving = ref(false);
const dirtyRows = ref(new Set<number>());
const currentSheet = ref('');

const sheets = computed(() => {
  const uniqueSheets = [...new Set(rows.value.map(r => r.sheet_name))];
  return uniqueSheets;
});

const filteredRows = computed(() => {
  if (!currentSheet.value) return rows.value;
  return rows.value.filter(r => r.sheet_name === currentSheet.value);
});

const headers = computed(() => {
  if (filteredRows.value.length === 0) return [];
  return Object.keys(filteredRows.value[0].data);
});

const isDirty = computed(() => dirtyRows.value.size > 0);

// Set initial sheet when rows are loaded
watch(sheets, (newSheets) => {
  if (newSheets.length > 0 && !currentSheet.value) {
    currentSheet.value = newSheets[0];
  }
});

const fetchData = async () => {
  loading.value = true;
  try {
    const [fileRows, imports] = await Promise.all([
      GetFileRows(fileId),
      GetImports()
    ]);
    rows.value = fileRows || [];
    
    const currentFile = imports?.find(f => f.id === fileId);
    if (currentFile) {
      fileName.value = currentFile.name;
    }
  } catch (error) {
    console.error('Failed to fetch data:', error);
  } finally {
    loading.value = false;
  }
};

const markDirty = (row: FileRow) => {
  dirtyRows.value.add(row.id);
};

const saveChanges = async () => {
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
    alert('Зміни збережено успішно!');
  } catch (error) {
    console.error('Failed to save changes:', error);
    alert('Помилка при збереженні: ' + error);
  } finally {
    saving.value = false;
  }
};

const goBack = () => {
  if (isDirty.value && !confirm('Є незбережені зміни. Ви впевнені, що хочете вийти?')) {
    return;
  }
  router.push({ name: 'Import' });
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.editor-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  color: #e2e8f0;
  background: #0f172a;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem 2rem;
  background: rgba(30, 41, 59, 0.5);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  flex-shrink: 0;
  min-height: 4rem;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  flex: 1;
}

.btn-back {
  background: transparent;
  color: #94a3b8;
  border: 1px solid rgba(148, 163, 184, 0.3);
  padding: 0.5rem 1rem;
  border-radius: 0.375rem;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
  white-space: nowrap;
  font-size: 0.875rem;
}

.btn-back:hover {
  color: white;
  border-color: white;
  background: rgba(255, 255, 255, 0.05);
}

h1 {
  font-size: 1.5rem;
  font-weight: 700;
  margin: 0;
  background: linear-gradient(to right, #60a5fa, #a78bfa);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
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
  flex-shrink: 0;
  white-space: nowrap;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-1px);
  filter: brightness(1.1);
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.editor-content {
  flex: 1;
  overflow: hidden;
  padding: 1.5rem 2rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.tab-bar {
  display: flex;
  gap: 0.25rem;
  padding: 0.375rem;
  background: rgba(30, 41, 59, 0.5);
  border-radius: 0.75rem;
  border: 1px solid rgba(255, 255, 255, 0.1);
  width: fit-content;
  max-width: 100%;
  overflow-x: auto;
  scrollbar-width: none; /* Firefox */
}

.tab-bar::-webkit-scrollbar {
  display: none; /* Chrome/Safari */
}

.tab-btn {
  background: transparent;
  color: #94a3b8;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 0.5rem;
  font-weight: 600;
  font-size: 0.8125rem;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.tab-btn:hover {
  color: white;
  background: rgba(255, 255, 255, 0.05);
}

.tab-btn.active {
  background: #3b82f6;
  color: white;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}

.table-wrapper {
  height: 100%;
  overflow: auto;
  background: rgba(30, 41, 59, 0.7);
  border-radius: 1rem;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

table {
  width: 100%;
  border-collapse: collapse;
}

th {
  position: sticky;
  top: 0;
  background: #1e293b;
  padding: 1rem;
  font-weight: 600;
  color: #94a3b8;
  text-align: left;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  z-index: 10;
  border-bottom: 2px solid rgba(255, 255, 255, 0.1);
}

td {
  padding: 0.5rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.cell-input {
  width: 100%;
  background: transparent;
  border: 1px solid transparent;
  color: #e2e8f0;
  padding: 0.5rem;
  border-radius: 0.25rem;
  transition: all 0.2s;
}

.cell-input:focus {
  outline: none;
  background: rgba(255, 255, 255, 0.05);
  border-color: rgba(59, 130, 246, 0.5);
}

.loading-state, .empty-state {
  padding: 4rem;
  text-align: center;
  color: #64748b;
}
</style>
