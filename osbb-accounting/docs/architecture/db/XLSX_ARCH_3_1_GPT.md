# XLSX_ARCH_3_1_GPT
## Архітектура SQLite для зберігання історії XLSX та подальшого парсингу в доменні моделі

---

## 1. Призначення архітектури

Дана архітектура призначена для систем, у яких:

- Excel (`.xlsx`) використовується як **джерело історичних даних**, а не як робоча БД;
- дані з Excel імпортуються **без жорсткої привʼязки до схеми**;
- подальша робота виконується з **доменними моделями** (Go-структурами);
- необхідна **відтворюваність, аудит і можливість повторного парсингу**.

Архітектура **ARCH 3.1** є модифікованою версією JSON-підходу (ARCH 3) з додаванням:
- структурних метаданих;
- адресації Excel;
- історії змін.

---

## 2. Архітектурний принцип

### Data Pipeline

```text
XLSX
 ↓
RAW SQLite (ARCH 3.1)
 ↓
Parser (versioned, schema-aware)
 ↓
Domain Models (Go)
 ↓
Domain Tables (SQLite / PostgreSQL)

Ролі шарів
Шар	Роль
RAW (ARCH 3.1)	Історія, staging, відтворюваність
Parser	Валідація, мапінг, контроль
Domain	Бізнес-логіка, аналітика, UI

RAW-шар не є джерелом істини для бізнесу, але є джерелом істини для історії.

3. Логічна ER-структура
imported_files
  └── file_sheets
        ├── sheet_columns
        ├── sheet_rows
        │     └── row_versions
        └── row_parse_errors

4. Опис таблиць (DDL)
4.1 imported_files — реєстр XLSX-файлів
CREATE TABLE imported_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    checksum TEXT,
    uploaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status TEXT DEFAULT 'uploaded', -- uploaded | parsed | archived
    description TEXT
);


Призначення:

зберігання історії імпорту;

запобігання дублюванню;

контроль версій файлів.

4.2 file_sheets — листи Excel
CREATE TABLE file_sheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    sheet_index INTEGER,
    FOREIGN KEY (file_id) REFERENCES imported_files(id) ON DELETE CASCADE
);

4.3 sheet_columns — метадані колонок
CREATE TABLE sheet_columns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    col_key TEXT NOT NULL,        -- A, B, price, amount
    col_header TEXT NOT NULL,     -- "Сума", "Дата"
    col_type TEXT DEFAULT 'TEXT', -- TEXT | INTEGER | REAL | DATE | BOOL
    col_order INTEGER,
    is_required BOOLEAN DEFAULT 0,
    is_visible BOOLEAN DEFAULT 1,
    FOREIGN KEY (sheet_id) REFERENCES file_sheets(id) ON DELETE CASCADE
);


Критично важлива таблиця.
Використовується для:

побудови UI;

ідентифікації таблиць;

роботи парсерів.

4.4 sheet_rows — рядки даних (JSON + адресація)
CREATE TABLE sheet_rows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,        -- номер рядка в Excel
    row_data JSON NOT NULL,            -- нормалізовані значення
    raw_cells JSON NOT NULL,           -- сирі Excel значення + формули
    checksum TEXT,
    is_valid BOOLEAN DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sheet_id) REFERENCES file_sheets(id) ON DELETE CASCADE
);


Приклад raw_cells:

{
  "A": "01.01.2024",
  "B": "Іваненко Іван",
  "C": "=A1*2"
}


Приклад row_data:

{
  "date": "2024-01-01",
  "person": "Іваненко Іван",
  "amount": 1200.50
}

4.5 row_versions — історія змін рядків (immutable)
CREATE TABLE row_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    row_data JSON NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (row_id) REFERENCES sheet_rows(id) ON DELETE CASCADE
);


Призначення:

аудит;

replay;

повторний парсинг.

4.6 row_parse_errors — помилки парсингу
CREATE TABLE row_parse_errors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    parser_version TEXT,
    error_message TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (row_id) REFERENCES sheet_rows(id) ON DELETE CASCADE
);

5. Індекси
CREATE INDEX idx_sheets_file ON file_sheets(file_id);
CREATE INDEX idx_columns_sheet ON sheet_columns(sheet_id);
CREATE INDEX idx_rows_sheet ON sheet_rows(sheet_id);
CREATE INDEX idx_versions_row ON row_versions(row_id);

6. Принципи роботи з даними
✅ Дозволено

append-only імпорт;

повторний парсинг;

читання RAW для дебагу.

❌ Заборонено

редагування RAW як бізнес-даних;

аналітика напряму по JSON;

використання RAW у фінальних звітах.

7. Взаємодія з доменними моделями
Traceability (обовʼязково)

Кожен доменний запис зберігає:

source_file_id
source_sheet_id
source_row_id


Це дозволяє:

показати походження даних;

перепарсити таблицю;

виконати аудит.

8. Коли використовувати ARCH 3.1

✔ Excel — вхідний артефакт
✔ Структури змінюються
✔ Є парсери
✔ Аналітика — в домені

❌ Excel — основна БД
❌ Потрібна SQL-аналітика по RAW
❌ Масове редагування комірок

9. Підсумок

ARCH 3.1 — це:

staging + history + audit;

оптимальний RAW-рівень для ETL;

ідеальний компаньйон до доменних моделей;

архітектура, готова до production.