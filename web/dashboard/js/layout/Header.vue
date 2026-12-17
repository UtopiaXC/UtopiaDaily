<template>
    <header class="h-14 bg-white dark:bg-[#18181c] flex items-center justify-between gap-2 px-3 sm:px-6 md:px-8 z-10 border-b border-zinc-200 dark:border-white/[0.09] transition-colors duration-150">
        <div class="flex items-center min-w-0 gap-2 flex-1">
            <n-button
                quaternary
                size="small"
                class="md:hidden -ml-1 shrink-0"
                @click="$emit('toggle-sidebar')"
            >
                <template #icon>
                    <span class="material-icons-outlined text-[20px]">menu</span>
                </template>
            </n-button>
            <h2 class="text-sm font-semibold text-zinc-700 dark:text-zinc-200 whitespace-nowrap overflow-hidden text-ellipsis">{{ currentTabLabel }}</h2>
        </div>

        <div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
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

            <div class="w-28 sm:w-44 md:w-52">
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
