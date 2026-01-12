import { ref, watch } from 'vue';
import { darkTheme, GlobalTheme } from 'naive-ui';

const THEME_KEY = 'osbb_theme';

export const isDark = ref(localStorage.getItem(THEME_KEY) !== 'light');

export const toggleTheme = () => {
    isDark.value = !isDark.value;
};

watch(isDark, (val) => {
    localStorage.setItem(THEME_KEY, val ? 'dark' : 'light');
    if (val) {
        document.documentElement.classList.add('dark');
    } else {
        document.documentElement.classList.remove('dark');
    }
}, { immediate: true });

export const currentTheme = ref<GlobalTheme | null>(isDark.value ? darkTheme : null);

watch(isDark, (val) => {
    currentTheme.value = val ? darkTheme : null;
});
