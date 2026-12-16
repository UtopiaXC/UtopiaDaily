<template>
    <header class="h-14 bg-white dark:bg-[#18181c] flex items-center justify-between px-4 md:px-8 z-10 border-b border-zinc-200 dark:border-white/[0.09] transition-colors duration-150">
        <div class="flex items-center min-w-0 gap-2">
            <n-button
                quaternary
                size="small"
                class="md:hidden -ml-1.5"
                @click="$emit('toggle-sidebar')"
            >
                <template #icon>
                    <span class="material-icons-outlined text-[20px]">menu</span>
                </template>
            </n-button>
            <h2 class="text-sm font-medium text-zinc-600 dark:text-zinc-300 truncate">{{ currentTabLabel }}</h2>
        </div>

        <div class="flex items-center gap-2.5">
            <a href="/" target="_blank" :title="t('frontend_cfg.open_newspaper')">
                <n-button secondary size="small">
                    <template #icon>
                        <span class="material-icons-outlined text-[16px]">newspaper</span>
                    </template>
                    <span class="hidden sm:inline">{{ t('common.newspaper') }}</span>
                </n-button>
            </a>

            <n-button
                quaternary
                size="small"
                @click="$emit('toggle-dark-mode')"
                :title="isDarkMode ? 'Light' : 'Dark'"
            >
                <template #icon>
                    <span class="material-icons-outlined text-[18px]">{{ isDarkMode ? 'light_mode' : 'dark_mode' }}</span>
                </template>
            </n-button>

            <div class="w-44 sm:w-52">
                <n-select
                    size="small"
                    :value="currentLocale"
                    @update:value="$emit('update:locale', $event)"
                    :options="uiLocaleOptions"
                    :consistent-menu-width="false"
                />
            </div>

            <n-tag type="success" size="small" round :bordered="false" class="hidden md:inline-flex">
                <span class="inline-flex items-center gap-1.5">
                    <span class="h-1.5 w-1.5 rounded-full bg-[#18a058] dark:bg-[#63e2b7]"></span>
                    <span>{{ t('common.online') }}</span>
                </span>
            </n-tag>
        </div>
    </header>
</template>

<script>
export default {
    props: {
        currentTabLabel: String,
        isDarkMode: Boolean,
        currentLocale: String,
        uiLocaleOptions: Array,
        t: Function
    },
    emits: ['toggle-dark-mode', 'update:locale', 'toggle-sidebar']
};
</script>
