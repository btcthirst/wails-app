# Інспекція застосунку OSBB Accounting - Рекомендації 02

**Дата інспекції:** 2026-01-13  
**Версія застосунку:** 0.0.1+

---

## 🎯 Пріоритизовані рекомендації

### Фаза 1: Якість коду (1 тиждень)

#### 1.1 Видалити Debug Code

**Проблема:**
```go
// service/import_service.go
fmt.Println(rows)
fmt.Println("i`m in")
```

**Рішення:**
```go
// Використати structured logging
slog.Debug("Validating sheet structure", "rowCount", len(rows))
slog.Debug("Header found in validation", "header", header)
```

#### 1.2 Обробити Ignored Errors

**Проблема:**
```go
jsonData, _ := json.Marshal(cells)
```

**Рішення:**
```go
jsonData, err := json.Marshal(cells)
if err != nil {
    slog.Error("Failed to marshal cells", "error", err, "rowIndex", rowIndex)
    continue // або return помилку
}
```

#### 1.3 Винести Hardcoded Strings в i18n

**Проблема:**
```vue
<!-- Settings.vue -->
<n-text strong>Темна тема</n-text>
```

**Рішення:**
```vue
<!-- Settings.vue -->
<n-text strong>{{ t('settings.darkTheme') }}</n-text>
```

```json
// locales/uk.json
{
  "settings": {
    "darkTheme": "Темна тема",
    // ...
  }
}
```

---

### Фаза 2: Validation Layer (1-2 тижні)

#### 2.1 Додати Validation Package

**Створити:** `internal/validation/validator.go`

```go
package validation

import (
    "errors"
    "fmt"
    "regexp"
    "strings"

    "github.com/btcthirst/osbb-accounting/internal/domain"
)

var (
    ErrInvalidFullName = errors.New("invalid full name")
    ErrInvalidPhone    = errors.New("invalid phone number")
    ErrInvalidPassport = errors.New("invalid passport")
)

type ValidationError struct {
    Field   string
    Message string
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
    var messages []string
    for _, err := range v {
        messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
    }
    return strings.Join(messages, "; ")
}

func ValidateOwner(owner *domain.Owner) error {
    var errs ValidationErrors

    // Validate FullName
    if strings.TrimSpace(owner.FullName) == "" {
        errs = append(errs, ValidationError{
            Field:   "full_name",
            Message: "повне ім'я обов'язкове",
        })
    }

    // Validate Phone (optional, but if present must be valid)
    if owner.Phone != "" {
        phoneRegex := regexp.MustCompile(`^\+380\d{9}$`)
        if !phoneRegex.MatchString(owner.Phone) {
            errs = append(errs, ValidationError{
                Field:   "phone",
                Message: "телефон повинен бути у форматі +380XXXXXXXXX",
            })
        }
    }

    // Validate Passport (optional, but if present must be valid)
    if owner.Passport != "" {
        passportRegex := regexp.MustCompile(`^[А-ЯІЇҐЄA-Z]{2}\d{6}$`)
        if !passportRegex.MatchString(owner.Passport) {
            errs = append(errs, ValidationError{
                Field:   "passport",
                Message: "паспорт повинен бути у форматі AA123456",
            })
        }
    }

    if len(errs) > 0 {
        return errs
    }

    return nil
}

func ValidateImportedFile(file *domain.ImportedFileRaw) error {
    var errs ValidationErrors

    if strings.TrimSpace(file.Filename) == "" {
        errs = append(errs, ValidationError{
            Field:   "filename",
            Message: "назва файлу обов'язкова",
        })
    }

    if file.Checksum == "" {
        errs = append(errs, ValidationError{
            Field:   "checksum",
            Message: "checksum обов'язковий",
        })
    }

    if len(errs) > 0 {
        return errs
    }

    return nil
}
```

#### 2.2 Використати Validation в Services

**Оновити:** `internal/service/owner_service.go`

```go
import (
    "github.com/btcthirst/osbb-accounting/internal/validation"
)

func (s *OwnerService) CreateOwner(ctx context.Context, owner domain.Owner) error {
    // Validate input
    if err := validation.ValidateOwner(&owner); err != nil {
        slog.Warn("Owner validation failed", "error", err)
        return fmt.Errorf("validation failed: %w", err)
    }

    slog.Info("Creating owner", "name", owner.FullName)
    id, err := s.repo.CreateOwner(ctx, &owner)
    if err != nil {
        slog.Error("Failed to create owner", "error", err)
        return err
    }

    for _, account := range owner.Accounts {
        if err := s.repo.AddOwnerAccount(ctx, id, account); err != nil {
            slog.Error("Failed to add owner account", "error", err)
        }
    }
    return nil
}
```

#### 2.3 Повернути Structured Errors на Frontend

**Створити:** `internal/api/errors.go`

```go
package api

type ErrorResponse struct {
    Code    string            `json:"code"`
    Message string            `json:"message"`
    Details map[string]string `json:"details,omitempty"`
}

func NewValidationError(err error) ErrorResponse {
    if vErrs, ok := err.(validation.ValidationErrors); ok {
        details := make(map[string]string)
        for _, vErr := range vErrs {
            details[vErr.Field] = vErr.Message
        }
        return ErrorResponse{
            Code:    "VALIDATION_ERROR",
            Message: "Невірні дані",
            Details: details,
        }
    }

    return ErrorResponse{
        Code:    "INTERNAL_ERROR",
        Message: err.Error(),
    }
}
```

**Використати у Wails bindings:**
```go
// У сервісі, який експонується через Wails
func (s *OwnerService) CreateOwner(ctx context.Context, owner domain.Owner) error {
    if err := validation.ValidateOwner(&owner); err != nil {
        // Wails автоматично серіалізує помилку в JSON
        return fmt.Errorf("VALIDATION_ERROR: %w", err)
    }
    // ...
}
```

**Обробити на Frontend:**
```typescript
try {
  await CreateOwner(formModel.value);
  message.success('Власника створено');
} catch (error) {
  const errorMsg = String(error);
  if (errorMsg.includes('VALIDATION_ERROR')) {
    message.error('Помилка валідації. Перевірте введені дані');
  } else {
    message.error('Помилка при збереженні');
  }
}
```

---

### Фаза 3: Configuration Management (3-5 днів)

#### 3.1 Створити Config Package

**Створити:** `internal/config/config.go`

```go
package config

import (
    "fmt"
    "os"

    "gopkg.in/yaml.v3"
)

type Config struct {
    Database DatabaseConfig `yaml:"database"`
    Server   ServerConfig   `yaml:"server"`
    Logging  LoggingConfig  `yaml:"logging"`
}

type DatabaseConfig struct {
    Path            string `yaml:"path"`
    MaxOpenConns    int    `yaml:"max_open_conns"`
    MaxIdleConns    int    `yaml:"max_idle_conns"`
    ConnMaxLifetime int    `yaml:"conn_max_lifetime"` // in minutes
}

type ServerConfig struct {
    WindowTitle string `yaml:"window_title"`
    Width       int    `yaml:"width"`
    Height      int    `yaml:"height"`
}

type LoggingConfig struct {
    Level      string `yaml:"level"` // debug, info, warn, error
    OutputPath string `yaml:"output_path"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }

    // Set defaults
    if cfg.Database.MaxOpenConns == 0 {
        cfg.Database.MaxOpenConns = 25
    }
    if cfg.Database.MaxIdleConns == 0 {
        cfg.Database.MaxIdleConns = 5
    }
    if cfg.Server.Width == 0 {
        cfg.Server.Width = 1280
    }
    if cfg.Server.Height == 0 {
        cfg.Server.Height = 720
    }

    return &cfg, nil
}
```

#### 3.2 Створити Config File

**Створити:** `config.yaml`

```yaml
database:
  path: "osbb.db"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5 # minutes

server:
  window_title: "OSBB Accounting"
  width: 1280
  height: 720

logging:
  level: "info"
  output_path: "logs/app.log"
```

**Створити:** `config.dev.yaml`

```yaml
database:
  path: "osbb_dev.db"
  max_open_conns: 10
  max_idle_conns: 2

logging:
  level: "debug"
  output_path: "logs/app_dev.log"
```

#### 3.3 Використати в main.go

```go
package main

import (
    "flag"
    "log/slog"
    "os"

    "github.com/btcthirst/osbb-accounting/internal/config"
    "github.com/btcthirst/osbb-accounting/internal/storage"
    "github.com/btcthirst/osbb-accounting/pkg/logger"
)

func main() {
    configPath := flag.String("config", "config.yaml", "path to config file")
    flag.Parse()

    // Load config
    cfg, err := config.Load(*configPath)
    if err != nil {
        slog.Error("Failed to load config", "error", err)
        os.Exit(1)
    }

    // Initialize logger with config
    logger.Init(parseLogLevel(cfg.Logging.Level))
    slog.Info("Starting application", "config", *configPath)

    // Initialize database with config
    dbInstance, err := storage.NewSQLiteStorageWithConfig(cfg.Database)
    if err != nil {
        slog.Error("Failed to initialize database", "error", err)
        os.Exit(1)
    }

    // ...rest of initialization

    app.Window.NewWithOptions(application.WebviewWindowOptions{
        Title:  cfg.Server.WindowTitle,
        Width:  uint(cfg.Server.Width),
        Height: uint(cfg.Server.Height),
        // ...
    })

    // ...
}

func parseLogLevel(level string) slog.Level {
    switch level {
    case "debug":
        return slog.LevelDebug
    case "info":
        return slog.LevelInfo
    case "warn":
        return slog.LevelWarn
    case "error":
        return slog.LevelError
    default:
        return slog.LevelInfo
    }
}
```

---

### Фаза 4: Testing (2-3 тижні)

#### 4.1 Додати Unit Tests для Services

**Створити:** `internal/service/owner_service_test.go`

```go
package service_test

import (
    "context"
    "testing"

    "github.com/btcthirst/osbb-accounting/internal/domain"
    "github.com/btcthirst/osbb-accounting/internal/service"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// MockOwnerRepository
type MockOwnerRepository struct {
    mock.Mock
}

func (m *MockOwnerRepository) CreateOwner(ctx context.Context, owner *domain.Owner) (int64, error) {
    args := m.Called(ctx, owner)
    return args.Get(0).(int64), args.Error(1)
}

func (m *MockOwnerRepository) GetOwners(ctx context.Context) ([]domain.Owner, error) {
    args := m.Called(ctx)
    return args.Get(0).([]domain.Owner), args.Error(1)
}

func (m *MockOwnerRepository) UpdateOwner(ctx context.Context, owner *domain.Owner) error {
    args := m.Called(ctx, owner)
    return args.Error(0)
}

func (m *MockOwnerRepository) DeleteOwner(ctx context.Context, id int64) error {
    args := m.Called(ctx, id)
    return args.Error(0)
}

func (m *MockOwnerRepository) AddOwnerAccount(ctx context.Context, ownerID int64, account string) error {
    args := m.Called(ctx, ownerID, account)
    return args.Error(0)
}

func (m *MockOwnerRepository) GetOwnerAccounts(ctx context.Context, ownerID int64) ([]string, error) {
    args := m.Called(ctx, ownerID)
    return args.Get(0).([]string), args.Error(1)
}

func (m *MockOwnerRepository) DeleteOwnerAccounts(ctx context.Context, ownerID int64) error {
    args := m.Called(ctx, ownerID)
    return args.Error(0)
}

func (m *MockOwnerRepository) GetOwnerByFullName(ctx context.Context, fullName string) (*domain.Owner, error) {
    args := m.Called(ctx, fullName)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.Owner), args.Error(1)
}

func TestOwnerService_CreateOwner(t *testing.T) {
    mockRepo := new(MockOwnerRepository)
    service := service.NewOwnerService(mockRepo)

    owner := domain.Owner{
        FullName: "Іванов Іван Іванович",
        Phone:    "+380501234567",
        Accounts: []string{"123"},
    }

    mockRepo.On("CreateOwner", mock.Anything, &owner).Return(int64(1), nil)
    mockRepo.On("AddOwnerAccount", mock.Anything, int64(1), "123").Return(nil)

    err := service.CreateOwner(context.Background(), owner)

    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}

func TestOwnerService_GetOwners(t *testing.T) {
    mockRepo := new(MockOwnerRepository)
    service := service.NewOwnerService(mockRepo)

    expectedOwners := []domain.Owner{
        {ID: 1, FullName: "Іванов Іван Іванович"},
        {ID: 2, FullName: "Петров Петро Петрович"},
    }

    mockRepo.On("GetOwners", mock.Anything).Return(expectedOwners, nil)
    mockRepo.On("GetOwnerAccounts", mock.Anything, int64(1)).Return([]string{"123"}, nil)
    mockRepo.On("GetOwnerAccounts", mock.Anything, int64(2)).Return([]string{"456"}, nil)

    owners, err := service.GetOwners(context.Background())

    assert.NoError(t, err)
    assert.Len(t, owners, 2)
    assert.Equal(t, "Іванов Іван Іванович", owners[0].FullName)
    mockRepo.AssertExpectations(t)
}
```

**Запустити:**
```bash
go test ./internal/service/... -v -cover
```

#### 4.2 Додати Integration Tests

**Створити:** `internal/repository/integration_test.go`

```go
//go:build integration
// +build integration

package repository_test

import (
    "context"
    "database/sql"
    "os"
    "testing"

    "github.com/btcthirst/osbb-accounting/internal/domain"
    "github.com/btcthirst/osbb-accounting/internal/repository"
    "github.com/btcthirst/osbb-accounting/internal/storage"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
    dbPath := "test_" + t.Name() + ".db"
    t.Cleanup(func() {
        os.Remove(dbPath)
    })

    db, err := storage.NewSQLiteStorage(dbPath)
    require.NoError(t, err)

    return db
}

func TestSQLiteOwnerRepository_CreateAndGet(t *testing.T) {
    db := setupTestDB(t)
    repo := repository.NewSQLiteOwnerRepository(db)

    owner := &domain.Owner{
        FullName: "Іванов Іван Іванович",
        Phone:    "+380501234567",
    }

    // Create
    id, err := repo.CreateOwner(context.Background(), owner)
    require.NoError(t, err)
    assert.Greater(t, id, int64(0))

    // Get
    found, err := repo.GetOwnerByFullName(context.Background(), owner.FullName)
    require.NoError(t, err)
    require.NotNil(t, found)
    assert.Equal(t, owner.FullName, found.FullName)
    assert.Equal(t, owner.Phone, found.Phone)
}
```

**Запустити:**
```bash
go test ./internal/repository/... -tags=integration -v
```

#### 4.3 Додати Frontend Component Tests

**Встановити:**
```bash
cd frontend
npm install -D @testing-library/vue @testing-library/user-event vitest jsdom
```

**Створити:** `frontend/vitest.config.ts`

```typescript
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  test: {
    globals: true,
    environment: 'jsdom',
  },
})
```

**Створити:** `frontend/src/components/EditableCell.test.ts`

```typescript
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@testing-library/vue'
import EditableCell from './EditableCell.vue'

describe('EditableCell', () => {
  it('renders value correctly', () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Test Value',
      },
    })

    expect(wrapper.text()).toBe('Test Value')
  })

  it('switches to edit mode on click', async () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Test Value',
      },
    })

    await wrapper.trigger('click')
    const input = wrapper.find('input')
    expect(input.exists()).toBe(true)
  })

  it('emits update:value on blur', async () => {
    const wrapper = mount(EditableCell, {
      props: {
        value: 'Initial',
      },
    })

    await wrapper.trigger('click')
    const input = wrapper.find('input')
    await input.setValue('Updated')
    await input.trigger('blur')

    expect(wrapper.emitted('updateValue')).toBeTruthy()
    expect(wrapper.emitted('updateValue')![0]).toEqual(['Updated'])
  })
})
```

**Запустити:**
```bash
npm run test
```

---

### Фаза 5: Performance & Security (1 тиждень)

#### 5.1 Database Connection Pooling

**Оновити:** `internal/storage/sqlite.go`

```go
func NewSQLiteStorageWithConfig(cfg DatabaseConfig) (*sql.DB, error) {
    slog.Info("Initializing SQLite storage", "path", cfg.Path)
    db, err := sql.Open("sqlite", cfg.Path)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Configure connection pool
    db.SetMaxOpenConns(cfg.MaxOpenConns)
    db.SetMaxIdleConns(cfg.MaxIdleConns)
    db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)

    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    if err := runMigrations(db); err != nil {
        return nil, fmt.Errorf("failed to run migrations: %w", err)
    }

    return db, nil
}
```

#### 5.2 Input Sanitization

**Створити:** `internal/security/sanitize.go`

```go
package security

import (
    "html"
    "strings"
)

// SanitizeString видаляє небезпечні символи з рядка
func SanitizeString(s string) string {
    // HTML escape
    s = html.EscapeString(s)
    
    // Trim whitespace
    s = strings.TrimSpace(s)
    
    // Remove null bytes
    s = strings.ReplaceAll(s, "\x00", "")
    
    return s
}

// SanitizeOwnerInput очищує вхідні дані власника
func SanitizeOwnerInput(fullName, phone, passport, additionalData string) (string, string, string, string) {
    return SanitizeString(fullName),
           SanitizeString(phone),
           SanitizeString(passport),
           SanitizeString(additionalData)
}
```

**Використати:**
```go
func (s *OwnerService) CreateOwner(ctx context.Context, owner domain.Owner) error {
    // Sanitize inputs
    owner.FullName, owner.Phone, owner.Passport, owner.AdditionalData =
        security.SanitizeOwnerInput(owner.FullName, owner.Phone, owner.Passport, owner.AdditionalData)
    
    // Validate
    if err := validation.ValidateOwner(&owner); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }
    
    // ...
}
```

#### 5.3 Frontend Lazy Loading

**Оновити:** `frontend/src/router/index.ts`

```typescript
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'Home',
      component: () => import('../views/Home.vue'), // Lazy load
    },
    {
      path: '/import',
      name: 'Import',
      component: () => import('../views/Import.vue'),
    },
    {
      path: '/owners',
      name: 'Owners',
      component: () => import('../views/Owners.vue'),
    },
    {
      path: '/file/:id',
      name: 'FileEditor',
      component: () => import('../views/FileEditor.vue'),
    },
    {
      path: '/settings',
      name: 'Settings',
      component: () => import('../views/Settings.vue'),
    },
    {
      path: '/about',
      name: 'About',
      component: () => import('../views/About.vue'),
    },
  ],
})

export default router
```

#### 5.4 Debounce Search Input

**Оновити:** `frontend/src/views/Import.vue`

```typescript
import { ref, computed, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'

const searchQuery = ref('')
const debouncedSearch = ref('')

const debouncedUpdate = useDebounceFn((value: string) => {
  debouncedSearch.value = value
}, 300)

watch(searchQuery, (newValue) => {
  debouncedUpdate(newValue)
})

const filteredImports = computed(() => {
  if (!debouncedSearch.value) return imports.value
  const query = debouncedSearch.value.toLowerCase()
  return imports.value.filter(item => 
    item.name.toLowerCase().includes(query)
  )
})
```

---

## 📋 Чек-лист впровадження

### Швидкі виправлення (1-2 дні)
- [ ] Видалити `fmt.Println` debug code
- [ ] Обробити ignored errors (`_` в marshal/unmarshal)
- [ ] Винести hardcoded strings в i18n
- [ ] Додати constants для magic numbers

### Короткострокові (1-2 тижні)
- [ ] Створити validation package
- [ ] Додати validation в усі services
- [ ] Створити config management
- [ ] Додати structured error responses
- [ ] Покращити TypeScript typing (видалити `@ts-ignore`)

### Середньострокові (2-4 тижні)
- [ ] Написати unit tests (target >70% coverage)
- [ ] Додати integration tests для repositories
- [ ] Створити frontend component tests
- [ ] Додати E2E тести (Playwright)
- [ ] Налаштувати CI/CD pipeline

### Довгострокові (1-2 місяці)
- [ ] Performance optimization (connection pooling, indexing)
- [ ] Security hardening (input sanitization, CSRF protection)
- [ ] Monitoring та metrics (Prometheus/Grafana)
- [ ] Backup strategy
- [ ] Documentation coverage

---

## 🎯 Висновок

Проєкт знаходиться на **відмінній траєкторії**. Основні архітектурні рішення прийняті правильно, код чистий і підтримуваний. Головний фокус зараз — **якість через тестування** та **надійність через validation**.

Рекомендований порядок впровадження:
1. Швидкі виправлення (debug code, errors)
2. Validation layer
3. Configuration management
4. Comprehensive testing
5. Performance & security enhancements

З впровадженням цих рекомендацій проєкт буде готовий до production deployment.
