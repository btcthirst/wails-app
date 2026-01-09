<template>
  <div v-if="!isEditing" class="cell-text" @click="handleClick">
    {{ value || ' ' }}
  </div>
  <n-input
    v-else
    ref="inputRef"
    :value="value"
    size="small"
    @update:value="handleUpdate"
    @blur="handleBlur"
    @keyup.enter="handleBlur"
  />
</template>

<script setup lang="ts">
import { ref, nextTick } from 'vue';
import { NInput } from 'naive-ui';

const props = defineProps<{
  value: string;
}>();

const emit = defineEmits<{
  (e: 'updateValue', value: string): void;
}>();

const isEditing = ref(false);
const inputRef = ref<any>(null);

const handleClick = () => {
  isEditing.value = true;
  nextTick(() => {
    inputRef.value?.focus();
  });
};

const handleBlur = () => {
  isEditing.value = false;
};

const handleUpdate = (v: string) => {
  emit('updateValue', v);
};
</script>

<style scoped>
.cell-text {
  padding: 4px 8px;
  border-radius: 4px;
  transition: background 0.2s;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-height: 24px;
  width: 100%;
  cursor: text;
}

.cell-text:hover {
  background: rgba(255, 255, 255, 0.05);
}
</style>
