<template>
    <span class="inline-flex items-center gap-1.5 text-xs px-2.5 py-1 rounded-md border transition-colors" :class="badgeClass">
        <span
            class="material-icons-outlined text-[14px]"
            :class="{ 'animate-spin': status === 'saving' }"
        >
            {{ iconName }}
        </span>
        <span>{{ labelText }}</span>
    </span>
</template>

<script>
export default {
    name: 'AutoSaveStatus',
    props: {
        status: { type: String, default: 'idle' },
        t: { type: Function, required: true }
    },
    computed: {
        iconName() {
            switch (this.status) {
                case 'saving':
                    return 'sync';
                case 'saved':
                    return 'check_circle';
                case 'error':
                    return 'error_outline';
                default:
                    return 'cloud_done';
            }
        },
        labelText() {
            switch (this.status) {
                case 'saving':
                    return this.t('common.saving');
                case 'saved':
                    return this.t('common.auto_saved');
                case 'error':
                    return this.t('common.save_failed');
                default:
                    return this.t('common.auto_save_ready');
            }
        },
        badgeClass() {
            switch (this.status) {
                case 'saving':
                    return 'bg-amber-50 dark:bg-amber-950/30 border-amber-200 dark:border-amber-900/60 text-amber-700 dark:text-amber-300';
                case 'saved':
                    return 'bg-emerald-50 dark:bg-[#63e2b7]/10 border-emerald-200 dark:border-[#63e2b7]/30 text-[#18a058] dark:text-[#63e2b7]';
                case 'error':
                    return 'bg-rose-50 dark:bg-rose-950/30 border-rose-200 dark:border-rose-900/60 text-rose-700 dark:text-rose-300';
                default:
                    return 'bg-zinc-50 dark:bg-[#222227] border-zinc-200 dark:border-white/[0.08] text-zinc-500 dark:text-zinc-400';
            }
        }
    }
};
</script>
