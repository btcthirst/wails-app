Архітектура SQLite для динамічного імпорту та обробки Excel (XLSX)Цей документ описує схему бази даних SQLite, розроблену для ефективного зберігання, відображення та редагування даних з Excel-файлів, структура яких може бути невідомою або змінною.1. Концепція: Гібридна модель (JSON Storage)Традиційний підхід "одна таблиця Excel = одна таблиця SQL" погано працює, коли структура файлів часто змінюється. Ми використовуємо гібридний підхід:Реляційні таблиці для метаданих (файли, вкладки, опис колонок).NoSQL підхід (JSON) для зберігання самих даних рядків.Це дозволяє:Завантажувати файли з довільною кількістю колонок без зміни схеми БД (ALTER TABLE).Зберігати "сирі" дані, валідувати їх та виправляти помилки прямо в базі.Динамічно будувати інтерфейс (UI Grid) на основі метаданих.2. Логічна структура (ER-діаграма)[ imported_files ] (Реєстр файлів)
       | 1
       |
       | *
[ file_sheets ] (Вкладки/Аркуші) 
       | 1 -----------------------+
       | * | *
[ sheet_columns ]           [ sheet_rows ]
(Назви та типи колонок)     (Дані у форматі JSON)
3. SQL Схема (DDL)Скопіюйте та виконайте цей код для створення структури бази даних.-- ==========================================
-- 1. ТАБЛИЦЯ ФАЙЛІВ
-- Зберігає загальну інформацію про завантаження
-- ==========================================
CREATE TABLE IF NOT EXISTS imported_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,                -- Оригінальна назва файлу (напр. "data.xlsx")
    upload_date DATETIME DEFAULT CURRENT_TIMESTAMP,
    status TEXT DEFAULT 'uploaded',        -- Статуси: uploaded, processed, archived
    description TEXT                       -- Коментар користувача
);

-- ==========================================
-- 2. ТАБЛИЦЯ АРКУШІВ (SHEETS)
-- Excel файл може мати кілька вкладок
-- ==========================================
CREATE TABLE IF NOT EXISTS file_sheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,              -- Назва вкладки (напр. "Sheet1", "Продажі")
    sheet_index INTEGER,                   -- Порядковий номер (0, 1...)
    FOREIGN KEY (file_id) REFERENCES imported_files(id) ON DELETE CASCADE
);

-- ==========================================
-- 3. ТАБЛИЦЯ КОЛОНОК (МЕТАДАНІ)
-- Описує структуру таблиці для відображення в UI
-- ==========================================
CREATE TABLE IF NOT EXISTS sheet_columns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    col_key TEXT NOT NULL,                 -- Ключ у JSON (напр. "A", "col_1" або "price")
    col_header TEXT NOT NULL,              -- Заголовок для користувача (напр. "Ціна товару")
    col_type TEXT DEFAULT 'TEXT',          -- Очікуваний тип: TEXT, INTEGER, REAL, DATE
    col_order INTEGER,                     -- Порядок відображення зліва направо
    is_visible BOOLEAN DEFAULT 1,          -- Чи показувати колонку
    FOREIGN KEY (sheet_id) REFERENCES file_sheets(id) ON DELETE CASCADE
);

-- ==========================================
-- 4. ТАБЛИЦЯ ДАНИХ (РЯДКИ)
-- Використовує JSON для гнучкості
-- ==========================================
CREATE TABLE IF NOT EXISTS sheet_rows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,            -- Номер рядка в оригінальному файлі
    row_data JSON NOT NULL,                -- Дані: {"col_1": "iPhone", "price": 1000}
    
    -- Поля для валідації та статусу обробки
    is_valid BOOLEAN DEFAULT 1,            -- 1 = OK, 0 = Помилка у даних
    error_message TEXT,                    -- Текст помилки (напр. "Ціна має бути числом")
    is_processed BOOLEAN DEFAULT 0,        -- Прапорець, що дані вже експортовані/використані
    
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (sheet_id) REFERENCES file_sheets(id) ON DELETE CASCADE
);

-- Індекси для прискорення роботи
CREATE INDEX IF NOT EXISTS idx_rows_sheet ON sheet_rows(sheet_id);
CREATE INDEX IF NOT EXISTS idx_cols_sheet ON sheet_columns(sheet_id);
4. Приклади роботи (SQL Queries)Вставка метаданих (Приклад для Python)Спочатку реєструємо, які колонки ми знайшли у файлі.INSERT INTO sheet_columns (sheet_id, col_key, col_header, col_type, col_order) 
VALUES 
(1, 'name', 'Назва товару', 'TEXT', 1),
(1, 'price', 'Ціна', 'REAL', 2),
(1, 'qty', 'Кількість', 'INTEGER', 3);
Вставка данихДані рядка конвертуються в JSON об'єкт.INSERT INTO sheet_rows (sheet_id, row_index, row_data) 
VALUES 
(1, 2, '{"name": "Ноутбук HP", "price": 15000.00, "qty": 5}'),
(1, 3, '{"name": "Мишка", "price": 500.00, "qty": 10}');
Читання даних (Відображення таблиці)Використовуємо json_extract (або ->>) для перетворення JSON назад у колонки.SELECT 
    row_index,
    json_extract(row_data, '$.name') AS Product,
    json_extract(row_data, '$.price') AS Price,
    json_extract(row_data, '$.qty') AS Quantity
FROM sheet_rows
WHERE sheet_id = 1
ORDER BY row_index;
Пошук та фільтраціяЗнайти товари, де ціна вища за 1000.SELECT * FROM sheet_rows
WHERE sheet_id = 1
AND CAST(json_extract(row_data, '$.price') AS REAL) > 1000;
Редагування коміркиКористувач виправив ціну в інтерфейсі. Оновлюємо тільки одне поле в JSON.UPDATE sheet_rows
SET 
    row_data = json_set(row_data, '$.price', 14500.00),
    updated_at = CURRENT_TIMESTAMP
WHERE id = 1; -- ID рядка
Валідація данихЗнайти рядки, де "Кількість" менша за нуль, і позначити їх як помилкові.UPDATE sheet_rows
SET 
    is_valid = 0,
    error_message = 'Кількість не може бути від’ємною'
WHERE sheet_id = 1
AND CAST(json_extract(row_data, '$.qty') AS INTEGER) < 0;
5. Переваги для розробкиНезалежність від схеми: Якщо завтра клієнт завантажить файл з додатковою колонкою "Колір", скрипт імпорту просто додасть ключ "color": "Red" в JSON. База даних не впаде з помилкою.Історія змін: Поле updated_at дозволяє бачити, коли запис редагували востаннє.Етапність ("Staging Area"): Ця структура діє як буфер. Спочатку дані завантажуються сюди ("сирі"), потім оператор їх перевіряє/править, і лише потім валідні дані (WHERE is_valid=1) переносяться в основні таблиці бізнес-логіки.