<template>
  <div class="owners-container">
    <div class="page-header">
      <h1 class="header-title">{{ $t('nav.owners') }}</h1>
      <n-button type="primary" @click="handleAdd">
        <template #icon>
          <n-icon><AddOutline /></n-icon>
        </template>
        {{ t('owners.addOwner') }}
      </n-button>
    </div>

    <n-card :bordered="false" class="glass-card table-card" content-style="display: flex; flex-direction: column; flex: 1; min-height: 0;">
      <div class="table-wrapper">
        <n-input
          v-model:value="searchQuery"
          :placeholder="t('owners.searchPlaceholder')"
          clearable
          class="search-input"
        >
          <template #prefix>
            <n-icon><SearchOutline /></n-icon>
          </template>
        </n-input>

        <n-data-table
          :columns="columns"
          :data="filteredOwners"
          :pagination="pagination"
          :bordered="false"
          :single-line="false"
          flex-height
          class="data-table"
        />
      </div>
    </n-card>

    <n-modal v-model:show="showModal" preset="card" :title="modalTitle" style="width: 600px">
      <n-form ref="formRef" :model="formModel" :rules="rules" label-placement="left" label-width="120" require-mark-placement="right-hanging">
        <n-form-item :label="t('owners.fullName')" path="full_name">
          <n-input v-model:value="formModel.full_name" :placeholder="t('owners.fullNamePlaceholder')" />
        </n-form-item>
        <n-form-item :label="t('owners.phone')" path="phone">
          <n-input v-model:value="formModel.phone" :placeholder="t('owners.phonePlaceholder')" />
        </n-form-item>
        <n-form-item :label="t('owners.passport')" path="passport">
          <n-input v-model:value="formModel.passport" :placeholder="t('owners.passportPlaceholder')" />
        </n-form-item>
        <n-form-item :label="t('owners.additionalData')" path="additional_data">
          <n-input v-model:value="formModel.additional_data" type="textarea" :placeholder="t('owners.additionalDataPlaceholder')" />
        </n-form-item>
        <n-form-item :label="t('owners.accounts')">
          <n-dynamic-tags v-model:value="formModel.accounts" />
        </n-form-item>
      </n-form>
      <template #footer>
        <div class="flex justify-end gap-2">
          <n-button @click="showModal = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" @click="handleSave" :loading="saving">{{ t('common.save') }}</n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue';
import { useI18n } from 'vue-i18n';
import { NButton, NCard, NDataTable, NInput, NIcon, NTag, NModal, NForm, NFormItem, NDynamicTags, useMessage, NDropdown, useDialog } from 'naive-ui';
import { SearchOutline, AddOutline, EllipsisVertical } from '@vicons/ionicons5';
import { GetOwners, UpdateOwner, CreateOwner, DeleteOwner } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/service/ownerservice';
import { Owner } from '../../bindings/github.com/btcthirst/osbb-accounting/internal/domain/models';
import { parseError } from '../utils/errorHandler';

const { t } = useI18n();
const message = useMessage();
const dialog = useDialog();

const owners = ref<Owner[]>([]);
const searchQuery = ref('');
const showModal = ref(false);
const saving = ref(false);
const isEdit = ref(false);
const formRef = ref(null);

const formModel = ref<Owner>({
  id: 0,
  full_name: '',
  last_name: '',
  first_name: '',
  middle_name: '',
  phone: '',
  passport: '',
  additional_data: '',
  accounts: []
});

const rules = {
  full_name: {
    required: true,
    message: 'Будь ласка, введіть ПІБ',
    trigger: ['blur', 'input']
  }
};

const modalTitle = computed(() => isEdit.value ? t('owners.editOwner') : t('owners.addOwner'));

const columns = [
  { title: 'ID', key: 'id', width: 60 },
  { title: 'ПІБ', key: 'full_name', sorter: 'default' as const },
  { title: 'Телефон', key: 'phone' },
  { title: 'Паспорт', key: 'passport' },
  { 
    title: 'Особові рахунки', 
    key: 'accounts',
    render(row: Owner) {
      if (!row.accounts || row.accounts.length === 0) return '-';
      return row.accounts.map(acc => {
        return h(NTag, { style: { marginRight: '6px' }, type: 'info', size: 'small' }, { default: () => acc });
      });
    }
  },
  {
    title: 'Дії',
    key: 'actions',
    width: 80,
    align: 'center' as const,
    render(row: Owner) {
      return h(
        NDropdown,
        {
          trigger: 'click',
          options: [
            {
              label: 'Редагувати',
              key: 'edit'
            },
            {
              label: 'Видалити',
              key: 'delete',
              props: {
                style: { color: '#d03050' }
              }
            }
          ],
          onSelect: (key: string) => handleAction(key, row)
        },
        {
          default: () => h(
            NButton,
            {
              size: 'small',
              quaternary: true,
              circle: true
            },
            { default: () => h(NIcon, null, { default: () => h(EllipsisVertical) }) }
          )
        }
      );
    }
  }
];

const pagination = { pageSize: 10 };

const filteredOwners = computed(() => {
  if (!searchQuery.value) return owners.value;
  const query = searchQuery.value.toLowerCase();
  return owners.value.filter(o => o.full_name.toLowerCase().includes(query));
});

onMounted(loadOwners);

async function loadOwners() {
  try {
    owners.value = await GetOwners();
  } catch (error) {
    console.error('Failed to load owners:', error);
    message.error('Не вдалося завантажити список власників');
  }
}

function handleAdd() {
  isEdit.value = false;
  formModel.value = {
    id: 0,
    full_name: '',
    last_name: '',
    first_name: '',
    middle_name: '',
    phone: '',
    passport: '',
    additional_data: '',
    accounts: []
  };
  showModal.value = true;
}

function handleAction(key: string, row: Owner) {
  if (key === 'edit') {
    handleEdit(row);
  } else if (key === 'delete') {
    handleDelete(row);
  }
}

function handleEdit(row: Owner) {
  isEdit.value = true;
  // Clone to avoid direct mutation of table data
  formModel.value = JSON.parse(JSON.stringify(row));
  // Ensure accounts is an array
  if (!formModel.value.accounts) {
    formModel.value.accounts = [];
  }
  showModal.value = true;
}

function handleDelete(row: Owner) {
  dialog.warning({
    title: 'Видалення власника',
    content: `Ви впевнені, що хочете видалити власника "${row.full_name}"?`,
    positiveText: 'Видалити',
    negativeText: 'Скасувати',
    onPositiveClick: async () => {
      try {
        await DeleteOwner(row.id);
        message.success('Власника видалено');
        await loadOwners();
      } catch (error) {
        console.error('Failed to delete owner:', error);
        message.error('Помилка при видаленні власника');
      }
    }
  });
}

async function handleSave() {
  // @ts-ignore
  formRef.value?.validate(async (errors) => {
    if (!errors) {
      saving.value = true;
      try {
        if (isEdit.value) {
          await UpdateOwner(formModel.value);
          message.success(t('owners.updated'));
        } else {
          await CreateOwner(formModel.value);
          message.success(t('owners.created'));
        }
        showModal.value = false;
        await loadOwners();
      } catch (error) {
        const { code, message: errMsg } = parseError(error);
        console.error('Failed to save owner:', error);
        if (code === 'VALIDATION_ERROR') {
          message.error(t('owners.validationFailed'));
        } else {
          message.error(t('owners.saveFailed'));
        }
      } finally {
        saving.value = false;
      }
    }
  });
}
</script>

<style scoped>
.owners-container {
  padding: 2rem;
  height: 100%;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  flex-shrink: 0;
}

.table-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

:deep(.n-card__content) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

.table-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  overflow: hidden;
  min-height: 0;
}

.data-table {
  flex: 1;
  height: 100%;
}

.search-input {
  max-width: 400px;
}


</style>
