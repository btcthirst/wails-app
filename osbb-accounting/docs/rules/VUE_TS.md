# Vue.js and TypeScript Rules and Guidelines

This document outlines the coding standards, conventions, and best practices for frontend development using Vue.js 3 and TypeScript in this project.

## 1. General Philosophy

- **Composition API**: We exclusively use the [Composition API](https://vuejs.org/guide/extras/composition-api-faq.html) with `<script setup>`.
- **TypeScript**: All code must be written in TypeScript.
- **Single File Components (SFC)**: Use `.vue` files for all components.

## 2. Project Structure

- **`src/components/`**: Reusable UI components.
- **`src/views/`**: Page-level components (if routing is used).
- **`src/assets/`**: Static assets like images and global styles.
- **`src/App.vue`**: The root component.
- **`src/main.ts`**: The application entry point.

## 3. Component Style

- **Script Setup**: Use `<script setup lang="ts">` for concise and type-safe components.
- **Order**: `<script setup>`, `<template>`, `<style>`.
- **Naming**:
  - **File Names**: Use `PascalCase` (e.g., `UserProfile.vue`).
  - **Component Names**: Use `PascalCase` in templates (e.g., `<UserProfile />`).
- **Props & Emits**: Use `defineProps` and `defineEmits` with type arguments.

```typescript
<script setup lang="ts">
interface Props {
  msg: string
  count?: number
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update', value: number): void
}>()
</script>
```

## 4. TypeScript Best Practices

- **Strict Mode**: `strict: true` is enabled in `tsconfig.json`. Do not disable it.
- **No `any`**: Avoid using `any`. Define interfaces or types for your data.
- **Type Inference**: Let TypeScript infer types where possible, but be explicit for function arguments and return types if complex.

## 5. State Management

- **Reactivity**: Use `ref` for primitive values and `reactive` for objects.
- **Stores**: For global state, use a simple reactive store pattern or Pinia (if added later).

## 6. Styling

- **Scoped Styles**: Use `<style scoped>` to prevent style leakage.
- **CSS Variables**: Use CSS variables for theming if needed.

## 7. Wails Integration

- **Runtime**: Use the `@wailsio/runtime` package for interacting with the Wails backend.
- **Bindings**: Use generated bindings from `wailsjs/` (or `frontend/bindings`) when calling Go methods to ensure type safety.
- **Events**: Use typed events for backend-to-frontend communication.

## 8. Linters and Formatters

- **ESLint & Prettier**: Ensure your editor is configured to use ESLint and Prettier (or Volar formatting).
- **Volar**: Use the Vue Language Features (Volar) extension for VS Code.
