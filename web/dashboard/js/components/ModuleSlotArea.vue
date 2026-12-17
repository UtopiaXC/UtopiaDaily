<template>
    <template v-for="item in items" :key="item.key">
        <iframe
            v-if="item.type === 'ui' && item.ui_entry"
            :ref="el => setFrameRef(item.key, el)"
            :src="buildPluginUiUrl(kind, moduleId, item.ui_entry)"
            sandbox="allow-scripts allow-popups"
            :style="{ height: frameHeights[item.key] || item.height || '220px' }"
            class="w-full rounded-lg border border-slate-200 dark:border-white/[0.09] bg-transparent overflow-hidden"
            @load="onFrameLoad(item)"
        ></iframe>
        <button
            v-else
            type="button"
            @click="$emit('trigger', item)"
            :disabled="Boolean(runningMap[runPrefix + item.key]) || disabled"
            :class="buttonClass(item)"
        >
            <span
                v-if="runningMap[runPrefix + item.key] || item.icon"
                class="material-icons text-[15px]"
                :class="{ 'animate-spin': Boolean(runningMap[runPrefix + item.key]) }"
            >
                {{ runningMap[runPrefix + item.key] ? 'sync' : item.icon }}
            </span>
            <span>{{ resolveLabel(item) }}</span>
        </button>
    </template>
</template>

<script>
export default {
    name: 'ModuleSlotArea',
    props: {
        items: { type: Array, default: () => [] },
        kind: { type: String, required: true },
        moduleId: { type: String, required: true },
        runningMap: { type: Object, default: () => ({}) },
        runPrefix: { type: String, default: '' },
        frameHeights: { type: Object, default: () => ({}) },
        disabled: { type: Boolean, default: false },
        compact: { type: Boolean, default: false },
        t: { type: Function, required: true },
        hasTranslation: { type: Function, required: true },
        registerFrame: { type: Function, default: null }
    },
    emits: ['trigger', 'frame-ready'],
    methods: {
        setFrameRef(key, el) {
            if (typeof this.registerFrame === 'function') {
                this.registerFrame(key, el);
            }
        },
        onFrameLoad(item) {
            this.$emit('frame-ready', item);
        },
        buildPluginUiUrl(kind, moduleId, entry) {
            const cleaned = String(entry || '').replace(/^\/+/, '');
            return `/plugins/${encodeURIComponent(kind)}/${encodeURIComponent(moduleId)}/ui/${cleaned}`;
        },
        resolveLabel(item) {
            if (item.label && this.hasTranslation(item.label)) {
                return this.t(item.label);
            }
            if (item.alt_label && this.hasTranslation(item.alt_label)) {
                return this.t(item.alt_label);
            }
            return item.key;
        },
        buttonClass(item) {
            const sizeCls = this.compact ? 'py-1.5 px-3 text-xs shrink-0' : 'text-xs py-1.5 px-3';
            if (item.variant === 'primary') {
                return `ui-btn-emerald ${sizeCls}`;
            }
            if (item.variant === 'danger') {
                return `ui-btn-danger ${sizeCls}`;
            }
            if (item.variant === 'accent') {
                return `ui-btn-secondary ${sizeCls} text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25`;
            }
            return `ui-btn-secondary ${sizeCls}`;
        }
    }
};
</script>
