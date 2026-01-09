# Технічні рекомендації

**Дата:** 2026-01-09  
**Версія:** 1.0

---

## 1. Backend архітектура

### 1.1 Dependency Injection для Database

**Поточна проблема:**
```go
// internal/db/db.go
var DB *sql.DB  // ❌ Глобальна змінна
```

**Рекомендоване рішення:**
```go
// internal/db/database.go
type Database struct {
    conn *sql.DB
}

func New(dsn string) (*Database, error) {
    conn, err := sql.Open("sqlite", dsn)
    if err != nil {
        return nil, err
    }
    return &Database{conn: conn}, nil
}

// internal/services/import_service.go
type ImportService struct {
    app *application.App
    db  *db.Database  // ✅ Dependency injection
}

func NewImportService(app *application.App, database *db.Database) *ImportService {
    return &ImportService{
        app: app,
        db:  database,
    }
}
```

---

### 1.2 Система міграцій

**Використати golang-migrate:**

```bash
go get -u github.com/golang-migrate/migrate/v4
```

**Структура:**
```
migrations/
├── 000001_create_imported_files.up.sql
├── 000001_create_imported_files.down.sql
├── 000002_create_file_rows.up.sql
├── 000002_create_file_rows.down.sql
└── 000003_add_indexes.up.sql
```

**Приклад міграції:**
```sql
-- 000003_add_indexes.up.sql
CREATE INDEX idx_file_rows_file_id ON file_rows(file_id);
CREATE INDEX idx_file_rows_sheet_name ON file_rows(sheet_name);
CREATE INDEX idx_imported_files_processed ON imported_files(processed);
```

---

### 1.3 Structured Logging

**Використати slog:**

```go
// internal/logger/logger.go
package logger

import (
    "log/slog"
    "os"
)

var Log *slog.Logger

func Init(level slog.Level) {
    opts := &slog.HandlerOptions{
        Level: level,
    }
    Log = slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

// Usage в сервісах
import "github.com/btcthirst/osbb-accounting/internal/logger"

func (s *ImportService) ProcessFile(fileID int64) error {
    logger.Log.Info("processing file", "file_id", fileID)
    
    // ...
    
    if err != nil {
        logger.Log.Error("failed to process file", 
            "file_id", fileID, 
            "error", err)
        return err
    }
    
    logger.Log.Info("file processed successfully", "file_id", fileID)
    return nil
}
```

---

### 1.4 Proper Error Handling

**Замість:**
```go
for i, row := range rows {
    // ...
    if err != nil {
        continue  // ❌ Тихе ігнорування
    }
}
```

**Використовувати:**
```go
import "github.com/hashicorp/go-multierror"

func (s *ImportService) ProcessFile(fileID int64) error {
    var result error
    
    for i, row := range rows {
        // ...
        if err != nil {
            logger.Log.Warn("failed to process row", 
                "row_index", i, 
                "error", err)
            result = multierror.Append(result, fmt.Errorf("row %d: %w", i, err))
            continue
        }
    }
    
    if result != nil {
        return fmt.Errorf("processed with %d errors: %w", 
            multierror.Len(result), result)
    }
    return nil
}
```

---

### 1.5 Валідація вхідних даних

```go
// internal/validation/validator.go
package validation

import (
    "fmt"
    "os"
    "path/filepath"
)

const (
    MaxFileSize = 50 * 1024 * 1024 // 50MB
)

var AllowedExtensions = []string{".xlsx", ".xls"}

func ValidateFile(path string) error {
    // Перевірка існування
    info, err := os.Stat(path)
    if err != nil {
        return fmt.Errorf("file not found: %w", err)
    }
    
    // Перевірка розміру
    if info.Size() > MaxFileSize {
        return fmt.Errorf("file too large: %d bytes (max %d)", 
            info.Size(), MaxFileSize)
    }
    
    // Перевірка розширення
    ext := filepath.Ext(path)
    allowed := false
    for _, allowedExt := range AllowedExtensions {
        if ext == allowedExt {
            allowed = true
            break
        }
    }
    if !allowed {
        return fmt.Errorf("invalid file extension: %s (allowed: %v)", 
            ext, AllowedExtensions)
    }
    
    return nil
}

// У ImportService
func (s *ImportService) ImportFile() (*ImportedFile, error) {
    // ...
    
    if err := validation.ValidateFile(selection); err != nil {
        return nil, err
    }
    
    // ...
}
```

---

## 2. Frontend архітектура

### 2.1 State Management з Pinia

**Встановлення:**
```bash
cd frontend
yarn add pinia
```

**Налаштування:**
```typescript
// frontend/src/stores/import.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { ImportedFile } from '../bindings/...'

export const useImportStore = defineStore('import', () => {
  const files = ref<ImportedFile[]>([])
  const loading = ref(false)
  
  const processedFiles = computed(() => 
    files.value.filter(f => f.processed)
  )
  
  const pendingFiles = computed(() => 
    files.value.filter(f => !f.processed)
  )
  
  async function fetchFiles() {
    loading.value = true
    try {
      files.value = await GetImports()
    } finally {
      loading.value = false
    }
  }
  
  return {
    files,
    loading,
    processedFiles,
    pendingFiles,
    fetchFiles
  }
})

// У компонентах
import { useImportStore } from '@/stores/import'

const importStore = useImportStore()
await importStore.fetchFiles()
```

---

### 2.2 Винесення EditableCell у окремий компонент

```typescript
// frontend/src/components/EditableCell.vue
<template>
  <n-input
    v-if="isEditing"
    ref="inputRef"
    :value="value"
    size="small"
    @update:value="$emit('update:value', $event)"
    @blur="isEditing = false"
    @keyup.enter="isEditing = false"
  />
  <div
    v-else
    class="cell-text"
    @click="handleClick"
  >
    {{ value || ' ' }}
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick } from 'vue'
import { NInput } from 'naive-ui'

defineProps<{
  value: string
}>()

defineEmits<{
  'update:value': [value: string]
}>()

const isEditing = ref(false)
const inputRef = ref<any>(null)

const handleClick = async () => {
  isEditing.value = true
  await nextTick()
  inputRef.value?.focus()
}
</script>

<style scoped>
.cell-text {
  padding: 4px 8px;
  border-radius: 4px;
  transition: background 0.2s;
  min-height: 24px;
  width: 100%;
  cursor: text;
}

.cell-text:hover {
  background: rgba(255, 255, 255, 0.05);
}
</style>
```

**Використання:**
```typescript
// У FileEditor.vue
import EditableCell from '@/components/EditableCell.vue'

// У columns computed
render(row) {
  return h(EditableCell, {
    value: row.data[colKey] || '',
    'onUpdate:value': (v: string) => {
      row.data[colKey] = v
      markDirty(row)
    }
  })
}
```

---

### 2.3 Debounce для автозбереження

```typescript
// frontend/src/composables/useDebounce.ts
import { ref } from 'vue'

export function useDebounce<T extends (...args: any[]) => any>(
  fn: T,
  delay: number
) {
  const timeoutId = ref<number>()
  
  return (...args: Parameters<T>) => {
    clearTimeout(timeoutId.value)
    timeoutId.value = setTimeout(() => {
      fn(...args)
    }, delay)
  }
}

// У FileEditor.vue
import { useDebounce } from '@/composables/useDebounce'

const debouncedSave = useDebounce(async (rowId: number, data: any) => {
  try {
    await UpdateRow(rowId, data)
  } catch (error) {
    console.error('Auto-save failed:', error)
  }
}, 1000)

const markDirty = (row: FileRow) => {
  dirtyRows.value.add(row.id)
  debouncedSave(row.id, row.data)  // Автозбереження через 1 сек
}
```

---

### 2.4 Повна інтернаціоналізація

**Витягти всі hardcoded strings:**

```json
// frontend/src/locales/uk.json
{
  "import": {
    "title": "Імпорт файлів",
    "importButton": "Імпортувати новий файл",
    "columns": {
      "id": "ID",
      "name": "Назва",
      "date": "Дата",
      "status": "Статус",
      "actions": "Дії"
    },
    "status": {
      "processed": "Оброблено",
      "pending": "Очікує"
    },
    "actions": {
      "process": "Обробити",
      "edit": "Редагувати",
      "delete": "Видалити"
    },
    "messages": {
      "importSuccess": "Файл імпортовано успішно",
      "importError": "Помилка при імпорті файлу",
      "processSuccess": "Файл оброблено успішно",
      "processError": "Помилка при обробці файлу"
    }
  },
  "fileEditor": {
    "title": "Редагування",
    "saveButton": "Зберегти зміни",
    "unsavedChanges": "Незбережені зміни",
    "confirmLeave": "Ви маєте незбережені зміни. Зберегти їх перед переходом?",
    "confirmExit": "Є незбережені зміни. Ви впевнені, що хочете вийти?"
  }
}
```

**Використання у компонентах:**
```vue
<template>
  <n-button type="primary" @click="handleImport">
    {{ t('import.importButton') }}
  </n-button>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
</script>
```

---

## 3. Тестування

### 3.1 Backend Unit тести

```go
// internal/services/import_service_test.go
package services_test

import (
    "testing"
    "github.com/btcthirst/osbb-accounting/internal/services"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestImportService_GetImports(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    defer db.Close()
    
    svc := services.NewImportService(nil, db)
    
    // Test
    imports, err := svc.GetImports()
    
    // Assert
    require.NoError(t, err)
    assert.NotNil(t, imports)
}

func setupTestDB(t *testing.T) *db.Database {
    // Створити in-memory SQLite
    database, err := db.New(":memory:")
    require.NoError(t, err)
    
    // Запустити міграції
    err = database.Migrate()
    require.NoError(t, err)
    
    return database
}
```

---

### 3.2 Frontend Component тести

```bash
cd frontend
yarn add -D vitest @vue/test-utils happy-dom
```

```typescript
// frontend/src/components/__tests__/EditableCell.spec.ts
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import EditableCell from '../EditableCell.vue'

describe('EditableCell', () => {
  it('renders value', () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Test Value'
      }
    })
    
    expect(wrapper.text()).toContain('Test Value')
  })
  
  it('enters edit mode on click', async () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Test'
      }
    })
    
    await wrapper.find('.cell-text').trigger('click')
    await wrapper.vm.$nextTick()
    
    expect(wrapper.find('input').exists()).toBe(true)
  })
  
  it('emits update on value change', async () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Original'
      }
    })
    
    await wrapper.find('.cell-text').trigger('click')
    await wrapper.find('input').setValue('Updated')
    
    expect(wrapper.emitted('update:value')).toBeTruthy()
    expect(wrapper.emitted('update:value')?.[0]).toEqual(['Updated'])
  })
})
```

---

### 3.3 E2E тести з Playwright

```bash
yarn add -D @playwright/test
```

```typescript
// frontend/e2e/import.spec.ts
import { test, expect } from '@playwright/test'

test('import workflow', async ({ page }) => {
  await page.goto('/#/import')
  
  // Перевірити заголовок
  await expect(page.locator('h1')).toContainText('Імпорт файлів')
  
  // Клікнути кнопку імпорту (буде діалог, mock не потрібен для Wails)
  await page.locator('button:has-text("Імпортувати")').click()
  
  // Перевірити що файл з'явився у таблиці
  await expect(page.locator('table tbody tr')).toHaveCount(1)
})
```

---

## 4. CI/CD

### 4.1 GitHub Actions

```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]

jobs:
  backend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.24'
      
      - name: Run tests
        run: go test -v -race -coverprofile=coverage.out ./...
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out

  frontend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Node
        uses: actions/setup-node@v3
        with:
          node-version: '18'
      
      - name: Install dependencies
        working-directory: ./frontend
        run: yarn install
      
      - name: Run tests
        working-directory: ./frontend
        run: yarn test
      
      - name: Lint
        working-directory: ./frontend
        run: yarn lint

  build:
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.24'
      
      - name: Set up Node
        uses: actions/setup-node@v3
        with:
          node-version: '18'
      
      - name: Install Wails
        run: go install github.com/wailsapp/wails/v3/cmd/wails3@latest
      
      - name: Build
        run: wails3 build
      
      - name: Upload artifacts
        uses: actions/upload-artifact@v3
        with:
          name: build-${{ matrix.os }}
          path: build/bin/
```

---

## 5. Додаткові покращення

### 5.1 Експорт у XLSX

```go
// internal/services/export_service.go
package services

import (
    "github.com/xuri/excelize/v2"
)

type ExportService struct {
    db *db.Database
}

func (s *ExportService) ExportToXLSX(fileID int64, outputPath string) error {
    f := excelize.NewFile()
    defer f.Close()
    
    // Отримати sheets
    sheets, err := s.db.GetFileSheets(fileID)
    if err != nil {
        return err
    }
    
    for i, sheetName := range sheets {
        if i == 0 {
            f.SetSheetName("Sheet1", sheetName)
        } else {
            f.NewSheet(sheetName)
        }
        
        // Отримати rows
        rows, err := s.db.GetSheetRows(fileID, sheetName)
        if err != nil {
            return err
        }
        
        // Записати дані
        for _, row := range rows {
            for colKey, value := range row.Data {
                colIndex, _ := strconv.Atoi(colKey)
                cell, _ := excelize.CoordinatesToCellName(colIndex+1, row.RowIndex+1)
                f.SetCellValue(sheetName, cell, value)
            }
        }
    }
    
    return f.SaveAs(outputPath)
}
```

---

### 5.2 Пошук та фільтрація

```vue
<!-- frontend/src/views/Import.vue -->
<template>
  <n-space vertical>
    <!-- Search bar -->
    <n-input 
      v-model:value="searchQuery" 
      placeholder="Пошук за назвою..."
      clearable
    >
      <template #prefix>
        <n-icon :component="SearchOutline" />
      </template>
    </n-input>
    
    <!-- Filter -->
    <n-select
      v-model:value="statusFilter"
      :options="statusOptions"
      placeholder="Фільтр за статусом"
    />
    
    <!-- Table -->
    <n-data-table :data="filteredImports" />
  </n-space>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

const searchQuery = ref('')
const statusFilter = ref<'all' | 'processed' | 'pending'>('all')

const statusOptions = [
  { label: 'Всі', value: 'all' },
  { label: 'Оброблені', value: 'processed' },
  { label: 'Очікують', value: 'pending' }
]

const filteredImports = computed(() => {
  let result = imports.value
  
  // Пошук
  if (searchQuery.value) {
    result = result.filter(f => 
      f.name.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }
  
  // Фільтр
  if (statusFilter.value !== 'all') {
    result = result.filter(f => 
      statusFilter.value === 'processed' ? f.processed : !f.processed
    )
  }
  
  return result
})
</script>
```

---

## 6. Performance оптимізації

### 6.1 Кешування у IndexedDB

```typescript
// frontend/src/utils/cache.ts
import { openDB, DBSchema } from 'idb'

interface CacheDB extends DBSchema {
  files: {
    key: number
    value: {
      id: number
      sheets: string[]
      timestamp: number
    }
  }
  rows: {
    key: string
    value: {
      fileId: number
      sheetName: string
      rows: FileRow[]
      timestamp: number
    }
  }
}

const CACHE_TTL = 5 * 60 * 1000 // 5 minutes

export async function getCachedSheetRows(
  fileId: number, 
  sheetName: string
): Promise<FileRow[] | null> {
  const db = await openDB<CacheDB>('file-cache', 1, {
    upgrade(db) {
      db.createObjectStore('files')
      db.createObjectStore('rows')
    }
  })
  
  const key = `${fileId}-${sheetName}`
  const cached = await db.get('rows', key)
  
  if (!cached) return null
  
  // Перевірити TTL
  if (Date.now() - cached.timestamp > CACHE_TTL) {
    await db.delete('rows', key)
    return null
  }
  
  return cached.rows
}
```

---

## 7. Документація

### 7.1 GoDoc коментарі

```go
// Package services provides business logic services for the application.
package services

// ImportService handles file import operations including XLSX file processing,
// storage, and retrieval.
type ImportService struct {
    app *application.App
    db  *db.Database
}

// NewImportService creates a new instance of ImportService with the provided
// application context and database connection.
func NewImportService(app *application.App, database *db.Database) *ImportService {
    return &ImportService{
        app: app,
        db:  database,
    }
}

// ImportFile opens a file selection dialog, validates the selected file,
// and stores its metadata in the database. Returns the imported file record
// or an error if the operation fails.
//
// Returns nil without error if the user cancels the file selection.
func (s *ImportService) ImportFile() (*ImportedFile, error) {
    // ...
}
```

---

### 7.2 JSDoc коментарі

```typescript
/**
 * Custom hook for debouncing function calls
 * 
 * @template T - Function type to debounce
 * @param fn - Function to debounce
 * @param delay - Delay in milliseconds
 * @returns Debounced version of the function
 * 
 * @example
 * const debouncedSave = useDebounce(saveData, 1000)
 * debouncedSave(data) // Will execute after 1 second
 */
export function useDebounce<T extends (...args: any[]) => any>(
  fn: T,
  delay: number
): (...args: Parameters<T>) => void {
  // ...
}
```

---

**Автор рекомендацій:** Antigravity AI  
**Версія:** 1.0  
**Дата:** 2026-01-09
