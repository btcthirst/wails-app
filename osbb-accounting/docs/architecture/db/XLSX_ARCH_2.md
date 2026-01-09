# SQLite схема для зберігання даних з Excel файлів

## Огляд

Ця база даних призначена для ефективного зберігання, редагування та опрацювання даних, витягнутих з Excel (XLSX) файлів. Структура підтримує множинні файли, аркуші, різні типи даних та повну історію змін.

## Архітектура бази даних

### Діаграма структури

```
files (файли)
  └── worksheets (аркуші)
       ├── columns (колонки)
       └── rows (рядки)
            └── cells (комірки) → change_history (історія змін)
```

## Опис таблиць

### 1. `files` - Файли

Зберігає метадані про завантажені Excel файли.

**Поля:**
- `id` - Унікальний ідентифікатор (Primary Key)
- `filename` - Ім'я файлу в системі (унікальне)
- `original_name` - Оригінальна назва файлу
- `file_size` - Розмір файлу в байтах
- `upload_date` - Дата завантаження
- `last_modified` - Дата останньої зміни
- `description` - Опис файлу

**SQL:**
```sql
CREATE TABLE files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    original_name TEXT NOT NULL,
    file_size INTEGER,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_modified TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    description TEXT,
    UNIQUE(filename)
);
```

### 2. `worksheets` - Аркуші

Зберігає інформацію про окремі аркуші Excel файлів.

**Поля:**
- `id` - Унікальний ідентифікатор
- `file_id` - Зв'язок з файлом
- `sheet_name` - Назва аркуша
- `sheet_index` - Порядковий номер аркуша
- `row_count` - Кількість рядків
- `column_count` - Кількість колонок
- `created_date` - Дата створення

**SQL:**
```sql
CREATE TABLE worksheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    sheet_index INTEGER NOT NULL,
    row_count INTEGER DEFAULT 0,
    column_count INTEGER DEFAULT 0,
    created_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    UNIQUE(file_id, sheet_name)
);
```

### 3. `columns` - Колонки

Описує структуру колонок для кожного аркуша.

**Поля:**
- `id` - Унікальний ідентифікатор
- `worksheet_id` - Зв'язок з аркушем
- `column_name` - Назва колонки
- `column_index` - Індекс колонки (A=1, B=2, etc.)
- `data_type` - Тип даних ('text', 'number', 'date', 'boolean', 'formula')
- `is_nullable` - Чи може бути NULL
- `description` - Опис колонки

**SQL:**
```sql
CREATE TABLE columns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    worksheet_id INTEGER NOT NULL,
    column_name TEXT NOT NULL,
    column_index INTEGER NOT NULL,
    data_type TEXT CHECK(data_type IN ('text', 'number', 'date', 'boolean', 'formula')) DEFAULT 'text',
    is_nullable BOOLEAN DEFAULT 1,
    description TEXT,
    FOREIGN KEY (worksheet_id) REFERENCES worksheets(id) ON DELETE CASCADE,
    UNIQUE(worksheet_id, column_index)
);
```

### 4. `rows` - Рядки

Зберігає інформацію про рядки даних.

**Поля:**
- `id` - Унікальний ідентифікатор
- `worksheet_id` - Зв'язок з аркушем
- `row_index` - Номер рядка
- `created_date` - Дата створення
- `modified_date` - Дата останньої зміни
- `is_deleted` - Позначка м'якого видалення

**SQL:**
```sql
CREATE TABLE rows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    worksheet_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,
    created_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    modified_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN DEFAULT 0,
    FOREIGN KEY (worksheet_id) REFERENCES worksheets(id) ON DELETE CASCADE,
    UNIQUE(worksheet_id, row_index)
);
```

### 5. `cells` - Комірки

Зберігає значення окремих комірок з підтримкою різних типів даних.

**Поля:**
- `id` - Унікальний ідентифікатор
- `row_id` - Зв'язок з рядком
- `column_id` - Зв'язок з колонкою
- `value_text` - Текстове значення
- `value_number` - Числове значення
- `value_date` - Дата
- `value_boolean` - Булеве значення
- `original_formula` - Оригінальна формула Excel
- `data_type` - Тип даних комірки
- `formatting_info` - JSON з інформацією про форматування
- `modified_date` - Дата останньої зміни

**SQL:**
```sql
CREATE TABLE cells (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    column_id INTEGER NOT NULL,
    value_text TEXT,
    value_number REAL,
    value_date TEXT,
    value_boolean INTEGER,
    original_formula TEXT,
    data_type TEXT CHECK(data_type IN ('text', 'number', 'date', 'boolean', 'formula')),
    formatting_info TEXT,
    modified_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (row_id) REFERENCES rows(id) ON DELETE CASCADE,
    FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE,
    UNIQUE(row_id, column_id)
);
```

### 6. `change_history` - Історія змін

Логує всі зміни даних для аудиту.

**Поля:**
- `id` - Унікальний ідентифікатор
- `cell_id` - Зв'язок з коміркою
- `old_value` - Старе значення
- `new_value` - Нове значення
- `change_type` - Тип зміни ('insert', 'update', 'delete')
- `changed_by` - Хто змінив
- `change_date` - Дата зміни

**SQL:**
```sql
CREATE TABLE change_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cell_id INTEGER,
    old_value TEXT,
    new_value TEXT,
    change_type TEXT CHECK(change_type IN ('insert', 'update', 'delete')),
    changed_by TEXT,
    change_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (cell_id) REFERENCES cells(id) ON DELETE SET NULL
);
```

## Індекси

Для оптимізації швидкості запитів створено наступні індекси:

```sql
CREATE INDEX idx_worksheets_file ON worksheets(file_id);
CREATE INDEX idx_columns_worksheet ON columns(worksheet_id);
CREATE INDEX idx_rows_worksheet ON rows(worksheet_id);
CREATE INDEX idx_rows_deleted ON rows(is_deleted);
CREATE INDEX idx_cells_row ON cells(row_id);
CREATE INDEX idx_cells_column ON cells(column_id);
CREATE INDEX idx_cells_data_type ON cells(data_type);
CREATE INDEX idx_change_history_cell ON change_history(cell_id);
CREATE INDEX idx_change_history_date ON change_history(change_date);
```

## Тригери

### 1. Оновлення часу модифікації файлу

```sql
CREATE TRIGGER update_file_modified
AFTER UPDATE ON worksheets
BEGIN
    UPDATE files SET last_modified = CURRENT_TIMESTAMP
    WHERE id = NEW.file_id;
END;
```

### 2. Оновлення часу модифікації рядка

```sql
CREATE TRIGGER update_row_modified
AFTER UPDATE ON cells
BEGIN
    UPDATE rows SET modified_date = CURRENT_TIMESTAMP
    WHERE id = NEW.row_id;
END;
```

### 3. Автоматичне логування змін

```sql
CREATE TRIGGER log_cell_changes
AFTER UPDATE ON cells
WHEN OLD.value_text != NEW.value_text 
   OR OLD.value_number != NEW.value_number
   OR OLD.value_date != NEW.value_date
   OR OLD.value_boolean != NEW.value_boolean
BEGIN
    INSERT INTO change_history (cell_id, old_value, new_value, change_type)
    VALUES (
        NEW.id,
        COALESCE(OLD.value_text, CAST(OLD.value_number AS TEXT), OLD.value_date, CAST(OLD.value_boolean AS TEXT)),
        COALESCE(NEW.value_text, CAST(NEW.value_number AS TEXT), NEW.value_date, CAST(NEW.value_boolean AS TEXT)),
        'update'
    );
END;
```

## View для перегляду даних

### `worksheet_data` - Зведене представлення

Зручне представлення для перегляду всіх даних в табличному форматі:

```sql
CREATE VIEW worksheet_data AS
SELECT 
    f.filename,
    w.sheet_name,
    r.row_index,
    c.column_name,
    COALESCE(
        cells.value_text,
        CAST(cells.value_number AS TEXT),
        cells.value_date,
        CAST(cells.value_boolean AS TEXT)
    ) as value,
    cells.data_type,
    cells.original_formula,
    r.modified_date
FROM cells
JOIN rows r ON cells.row_id = r.id
JOIN columns c ON cells.column_id = c.id
JOIN worksheets w ON r.worksheet_id = w.id
JOIN files f ON w.file_id = f.id
WHERE r.is_deleted = 0
ORDER BY f.id, w.id, r.row_index, c.column_index;
```

## Приклади використання

### 1. Додавання нового файлу

```sql
INSERT INTO files (filename, original_name, file_size, description)
VALUES ('data_2024.xlsx', 'Sales Data 2024.xlsx', 1048576, 'Річні дані продажів');
```

### 2. Створення аркуша

```sql
INSERT INTO worksheets (file_id, sheet_name, sheet_index, row_count, column_count)
VALUES (1, 'January', 0, 100, 5);
```

### 3. Визначення структури колонок

```sql
INSERT INTO columns (worksheet_id, column_name, column_index, data_type)
VALUES 
    (1, 'Дата', 1, 'date'),
    (1, 'Продукт', 2, 'text'),
    (1, 'Кількість', 3, 'number'),
    (1, 'Ціна', 4, 'number'),
    (1, 'Сума', 5, 'formula');
```

### 4. Додавання рядка з даними

```sql
-- Спочатку створюємо рядок
INSERT INTO rows (worksheet_id, row_index) VALUES (1, 1);

-- Потім додаємо дані в комірки
INSERT INTO cells (row_id, column_id, value_date, data_type)
VALUES (1, 1, '2024-01-15', 'date');

INSERT INTO cells (row_id, column_id, value_text, data_type)
VALUES (1, 2, 'Ноутбук', 'text');

INSERT INTO cells (row_id, column_id, value_number, data_type)
VALUES (1, 3, 5, 'number');

INSERT INTO cells (row_id, column_id, value_number, data_type)
VALUES (1, 4, 25000.00, 'number');

INSERT INTO cells (row_id, column_id, value_number, original_formula, data_type)
VALUES (1, 5, 125000.00, '=C1*D1', 'formula');
```

### 5. Оновлення значення комірки

```sql
UPDATE cells 
SET value_number = 30000.00, modified_date = CURRENT_TIMESTAMP
WHERE row_id = 1 AND column_id = 4;
```

### 6. Перегляд даних аркуша

```sql
SELECT * FROM worksheet_data
WHERE filename = 'data_2024.xlsx' AND sheet_name = 'January'
ORDER BY row_index, column_name;
```

### 7. Пошук по значенням

```sql
SELECT filename, sheet_name, row_index, column_name, value
FROM worksheet_data
WHERE value LIKE '%Ноутбук%';
```

### 8. М'яке видалення рядка

```sql
UPDATE rows 
SET is_deleted = 1 
WHERE id = 1;
```

### 9. Перегляд історії змін

```sql
SELECT 
    ch.change_date,
    f.filename,
    w.sheet_name,
    r.row_index,
    c.column_name,
    ch.old_value,
    ch.new_value,
    ch.changed_by
FROM change_history ch
JOIN cells ON ch.cell_id = cells.id
JOIN rows r ON cells.row_id = r.id
JOIN columns c ON cells.column_id = c.id
JOIN worksheets w ON r.worksheet_id = w.id
JOIN files f ON w.file_id = f.id
WHERE f.filename = 'data_2024.xlsx'
ORDER BY ch.change_date DESC;
```

### 10. Статистика по файлу

```sql
SELECT 
    f.filename,
    COUNT(DISTINCT w.id) as total_sheets,
    SUM(w.row_count) as total_rows,
    COUNT(DISTINCT c.id) as total_columns,
    COUNT(cells.id) as total_cells
FROM files f
LEFT JOIN worksheets w ON f.id = w.file_id
LEFT JOIN columns c ON w.id = c.worksheet_id
LEFT JOIN rows r ON w.id = r.worksheet_id
LEFT JOIN cells ON r.id = cells.row_id
WHERE f.id = 1
GROUP BY f.id;
```

## Переваги структури

### 1. Гнучкість
- Підтримка різних типів даних (текст, числа, дати, булеві значення, формули)
- Можливість зберігання множинних файлів та аркушів
- Збереження оригінального форматування через JSON

### 2. Ефективність
- Оптимізовані індекси для швидких запитів
- Нормалізована структура мінімізує дублювання даних
- View для спрощення складних запитів

### 3. Аудит та контроль
- Повна історія всіх змін
- Автоматичне логування через тригери
- М'яке видалення зберігає дані

### 4. Масштабованість
- Підходить для великих обсягів даних
- Ефективне використання пам'яті
- Можливість додавання нових полів без зміни структури

### 5. Зручність
- Зрозуміла логічна структура
- Готові представлення для швидкого доступу
- Підтримка складних запитів

## Рекомендації

### Продуктивність
1. Використовуйте транзакції при масових операціях
2. Регулярно виконуйте `VACUUM` для оптимізації БД
3. Аналізуйте плани запитів через `EXPLAIN QUERY PLAN`

### Обслуговування
1. Періодично очищайте стару історію змін
2. Створюйте резервні копії перед масовими операціями
3. Моніторте розмір бази даних

### Безпека
1. Валідуйте вхідні дані перед вставкою
2. Використовуйте параметризовані запити
3. Обмежуйте права доступу до бази даних

## Повний SQL скрипт

```sql
-- Створення всіх таблиць
CREATE TABLE files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    original_name TEXT NOT NULL,
    file_size INTEGER,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_modified TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    description TEXT,
    UNIQUE(filename)
);

CREATE TABLE worksheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    sheet_index INTEGER NOT NULL,
    row_count INTEGER DEFAULT 0,
    column_count INTEGER DEFAULT 0,
    created_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    UNIQUE(file_id, sheet_name)
);

CREATE TABLE columns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    worksheet_id INTEGER NOT NULL,
    column_name TEXT NOT NULL,
    column_index INTEGER NOT NULL,
    data_type TEXT CHECK(data_type IN ('text', 'number', 'date', 'boolean', 'formula')) DEFAULT 'text',
    is_nullable BOOLEAN DEFAULT 1,
    description TEXT,
    FOREIGN KEY (worksheet_id) REFERENCES worksheets(id) ON DELETE CASCADE,
    UNIQUE(worksheet_id, column_index)
);

CREATE TABLE rows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    worksheet_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,
    created_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    modified_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN DEFAULT 0,
    FOREIGN KEY (worksheet_id) REFERENCES worksheets(id) ON DELETE CASCADE,
    UNIQUE(worksheet_id, row_index)
);

CREATE TABLE cells (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    column_id INTEGER NOT NULL,
    value_text TEXT,
    value_number REAL,
    value_date TEXT,
    value_boolean INTEGER,
    original_formula TEXT,
    data_type TEXT CHECK(data_type IN ('text', 'number', 'date', 'boolean', 'formula')),
    formatting_info TEXT,
    modified_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (row_id) REFERENCES rows(id) ON DELETE CASCADE,
    FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE,
    UNIQUE(row_id, column_id)
);

CREATE TABLE change_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cell_id INTEGER,
    old_value TEXT,
    new_value TEXT,
    change_type TEXT CHECK(change_type IN ('insert', 'update', 'delete')),
    changed_by TEXT,
    change_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (cell_id) REFERENCES cells(id) ON DELETE SET NULL
);

-- Створення індексів
CREATE INDEX idx_worksheets_file ON worksheets(file_id);
CREATE INDEX idx_columns_worksheet ON columns(worksheet_id);
CREATE INDEX idx_rows_worksheet ON rows(worksheet_id);
CREATE INDEX idx_rows_deleted ON rows(is_deleted);
CREATE INDEX idx_cells_row ON cells(row_id);
CREATE INDEX idx_cells_column ON cells(column_id);
CREATE INDEX idx_cells_data_type ON cells(data_type);
CREATE INDEX idx_change_history_cell ON change_history(cell_id);
CREATE INDEX idx_change_history_date ON change_history(change_date);

-- Створення тригерів
CREATE TRIGGER update_file_modified
AFTER UPDATE ON worksheets
BEGIN
    UPDATE files SET last_modified = CURRENT_TIMESTAMP
    WHERE id = NEW.file_id;
END;

CREATE TRIGGER update_row_modified
AFTER UPDATE ON cells
BEGIN
    UPDATE rows SET modified_date = CURRENT_TIMESTAMP
    WHERE id = NEW.row_id;
END;

CREATE TRIGGER log_cell_changes
AFTER UPDATE ON cells
WHEN OLD.value_text != NEW.value_text 
   OR OLD.value_number != NEW.value_number
   OR OLD.value_date != NEW.value_date
   OR OLD.value_boolean != NEW.value_boolean
BEGIN
    INSERT INTO change_history (cell_id, old_value, new_value, change_type)
    VALUES (
        NEW.id,
        COALESCE(OLD.value_text, CAST(OLD.value_number AS TEXT), OLD.value_date, CAST(OLD.value_boolean AS TEXT)),
        COALESCE(NEW.value_text, CAST(NEW.value_number AS TEXT), NEW.value_date, CAST(NEW.value_boolean AS TEXT)),
        'update'
    );
END;

-- Створення view
CREATE VIEW worksheet_data AS
SELECT 
    f.filename,
    w.sheet_name,
    r.row_index,
    c.column_name,
    COALESCE(
        cells.value_text,
        CAST(cells.value_number AS TEXT),
        cells.value_date,
        CAST(cells.value_boolean AS TEXT)
    ) as value,
    cells.data_type,
    cells.original_formula,
    r.modified_date
FROM cells
JOIN rows r ON cells.row_id = r.id
JOIN columns c ON cells.column_id = c.id
JOIN worksheets w ON r.worksheet_id = w.id
JOIN files f ON w.file_id = f.id
WHERE r.is_deleted = 0
ORDER BY f.id, w.id, r.row_index, c.column_index;
```

## Висновок

Ця структура бази даних забезпечує повноцінне рішення для роботи з даними Excel файлів в SQLite. Вона поєднує гнучкість, продуктивність та зручність використання, дозволяючи ефективно зберігати, редагувати та опрацьовувати великі обсяги структурованих даних.