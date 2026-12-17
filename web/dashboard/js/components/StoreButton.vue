<template>
    <button
        type="button"
        @click="$emit('click')"
        class="ui-btn-secondary text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
        :class="buttonClass"
        :title="tooltipText"
    >
        <span class="material-icons text-[15px]">storefront</span>
        <span>{{ t('store.button') }}</span>
        <span
            v-if="updateCount > 0"
            class="inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 rounded-full bg-rose-500 text-white text-[11px] font-bold leading-none shadow-xs"
        >
            {{ updateCount > 99 ? '99+' : updateCount }}
        </span>
    </button>
</template>

<script>
import { countStoreUpdatesForKinds, fetchStoreUpdates } from '../utils/storeUpdates.js';

export default {
    props: {
        kinds: { type: Array, default: () => [] },
        buttonClass: { type: String, default: 'text-xs py-1.5 px-3' },
        title: { type: String, default: '' },
        t: { type: Function, required: true }
    },
    emits: ['click'],
    computed: {
        updateCount() {
            return countStoreUpdatesForKinds(this.kinds);
        },
        tooltipText() {
            if (this.updateCount > 0) {
                return this.t('store.updates_available').replace('{count}', String(this.updateCount));
            }
            return this.title || this.t('store.title');
        }
    },
    mounted() {
        fetchStoreUpdates();
    }
};
</script>
