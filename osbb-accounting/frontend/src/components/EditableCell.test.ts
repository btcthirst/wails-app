import { describe, it, expect, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import EditableCell from './EditableCell.vue';
import { NInput } from 'naive-ui';
import { nextTick } from 'vue';

describe('EditableCell.vue', () => {
    it('renders value when not editing', () => {
        const value = 'Test Value';
        const wrapper = mount(EditableCell, {
            props: { value }
        });

        expect(wrapper.text()).toContain(value);
        expect(wrapper.findComponent(NInput).exists()).toBe(false);
    });

    it('switches to edit mode on click', async () => {
        const wrapper = mount(EditableCell, {
            props: { value: 'Test' }
        });

        await wrapper.find('.cell-text').trigger('click');

        expect(wrapper.findComponent(NInput).exists()).toBe(true);
    });

    it('emits updateValue on input change', async () => {
        const wrapper = mount(EditableCell, {
            props: { value: 'Old' }
        });

        await wrapper.find('.cell-text').trigger('click');
        const input = wrapper.findComponent(NInput);

        // Naive UI NInput emits update:value
        await input.vm.$emit('update:value', 'New');

        expect(wrapper.emitted('updateValue')).toBeTruthy();
        expect(wrapper.emitted('updateValue')![0]).toEqual(['New']);
    });

    it('switches back to display mode on blur', async () => {
        const wrapper = mount(EditableCell, {
            props: { value: 'Test' }
        });

        await wrapper.find('.cell-text').trigger('click');
        expect(wrapper.findComponent(NInput).exists()).toBe(true);

        await wrapper.findComponent(NInput).vm.$emit('blur');
        await nextTick();

        expect(wrapper.findComponent(NInput).exists()).toBe(false);
        expect(wrapper.find('.cell-text').exists()).toBe(true);
    });
});
