# Запуск у режимі розробки з гарячим оновленням
.PHONY: dev
dev:
	wails3 dev

# Запуск у режимі розробки без регенерації біндінгів (швидше)
.PHONY: dev-skip
dev-skip:
	wails3 dev -skipbindings

# Збірка для поточної платформи
.PHONY: build
build:
	wails3 build

# Фінальна збірка для Windows (amd64)
.PHONY: build-windows
build-windows:
	wails3 build -platform windows/amd64

# Примусова генерація біндінгів для фронтенду
.PHONY: generate
generate:
	wails3 generate bindings -clean -ts

# Очищення та оновлення залежностей Go
.PHONY: tidy
tidy:
	go mod tidy

# Очищення проекту від тимчасових файлів та бази даних
.PHONY: clean
clean:
	rm -rf bin/
	rm -rf frontend/dist/
	rm -rf frontend/bindings/
	rm -f osbb.db

# Встановлення залежностей фронтенду через yarn
.PHONY: frontend-install
frontend-install:
	cd frontend && yarn install

# Збірка фронтенду через yarn
.PHONY: frontend-build
frontend-build:
	cd frontend && yarn build