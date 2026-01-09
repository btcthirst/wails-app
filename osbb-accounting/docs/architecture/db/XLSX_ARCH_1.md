# SQLite схема для ефективного зберігання даних з XLSX

Цей документ описує **масштабовану та гнучку схему бази даних SQLite**, призначену для:

* імпорту даних з Excel (`.xlsx`)
* збереження оригінальної структури таблиць
* відображення та редагування даних у UI (наприклад, Fyne)
* подальшої обробки, агрегації та експорту
* роботи з багатьма файлами та різними структурами таблиць

---

## 🎯 Архітектурна ідея

**Excel → Document → Sheet → Table → Row → Cell**

* один Excel-файл може містити багато листів
* один лист може містити кілька таблиць
* таблиці мають незалежні структури
* кожна комірка зберігає типізоване значення

---

## 🧱 Основні таблиці

### 1️⃣ documents — Excel-файли

```sql
CREATE TABLE documents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    filepath TEXT NOT NULL,
    checksum TEXT,
    imported_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

**Призначення:**

* зберігання метаданих файлів
* запобігання повторному імпорту через checksum

---

### 2️⃣ sheets — листи Excel

```sql
CREATE TABLE sheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    document_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    position INTEGER,
    FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE
);
```

**Призначення:**

* логічне групування даних
* збереження порядку листів

---

### 3️⃣ tables — логічні таблиці

```sql
CREATE TABLE tables (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    name TEXT,
    start_row INTEGER,
    end_row INTEGER,
    start_col INTEGER,
    end_col INTEGER,
    detected BOOLEAN DEFAULT 1,
    FOREIGN KEY (sheet_id) REFERENCES sheets(id) ON DELETE CASCADE
);
```

**Призначення:**

* підтримка кількох таблиць на одному листі
* можливість коригування меж таблиці

---

### 4️⃣ columns — колонки таблиці

```sql
CREATE TABLE columns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    position INTEGER NOT NULL,
    data_type TEXT, -- string, number, date, bool
    source_column TEXT, -- A, B, C...
    FOREIGN KEY (table_id) REFERENCES tables(id) ON DELETE CASCADE
);
```

**Призначення:**

* збереження структури таблиці
* типізація даних

---

### 5️⃣ rows — рядки таблиці

```sql
CREATE TABLE rows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,
    source_row INTEGER,
    FOREIGN KEY (table_id) REFERENCES tables(id) ON DELETE CASCADE
);
```

**Призначення:**

* незалежність від нумерації Excel
* можливість вставки/видалення рядків

---

### 6️⃣ cells — комірки (ключова таблиця)

```sql
CREATE TABLE cells (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    column_id INTEGER NOT NULL,
    value_text TEXT,
    value_number REAL,
    value_date TEXT,
    value_bool INTEGER,
    raw_value TEXT,
    FOREIGN KEY (row_id) REFERENCES rows(id) ON DELETE CASCADE,
    FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE,
    UNIQUE (row_id, column_id)
);
```

**Призначення:**

* повна типізація значень
* коректне редагування
* підтримка формул через `raw_value`

---

## 🔍 Додаткові таблиці (рекомендовано)

### 7️⃣ entities — сутності (ПІБ / компанії)

```sql
CREATE TABLE entities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL, -- person / company
    full_name TEXT,
    normalized_name TEXT
);
```

**Призначення:**

* нормалізація ПІБ
* незалежність від форматування

---

### 8️⃣ cell_entities — звʼязок комірок із сутностями

```sql
CREATE TABLE cell_entities (
    cell_id INTEGER NOT NULL,
    entity_id INTEGER NOT NULL,
    PRIMARY KEY (cell_id, entity_id),
    FOREIGN KEY (cell_id) REFERENCES cells(id),
    FOREIGN KEY (entity_id) REFERENCES entities(id)
);
```

**Призначення:**

* пошук усіх записів однієї людини в різних документах

---

### 9️⃣ audit_log — історія змін

```sql
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cell_id INTEGER,
    old_value TEXT,
    new_value TEXT,
    changed_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

**Призначення:**

* аудит змін
* бухгалтерський контроль

---

## ⚡ Індекси (обовʼязково)

```sql
CREATE INDEX idx_cells_row ON cells(row_id);
CREATE INDEX idx_cells_column ON cells(column_id);
CREATE INDEX idx_entities_name ON entities(normalized_name);
```

---

## 🔄 Типовий workflow

1. Імпорт XLSX → `documents`
2. Листи → `sheets`
3. Виявлення таблиць → `tables`
4. Хедери → `columns`
5. Дані → `rows` + `cells`
6. ПІБ → `entities`
7. UI (Fyne Table) → SQL JOIN `cells → rows → columns`

---

## 🧠 Переваги підходу

✅ підтримка будь-якої структури Excel

✅ типізовані дані

✅ масштабування

✅ безпечне редагування

✅ коректний експорт назад у XLSX

---

## 🚀 Можливі розширення

* Go-репозиторії (Clean Architecture)
* SQL-запити для UI
* експорт у XLSX без втрат формул і стилів
* автоматичне визначення ПІБ / дат / сум
* unit-тести

---

**Документ призначений для використання як технічна специфікація (`.md`).**
