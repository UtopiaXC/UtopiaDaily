<template>
    <transition name="modal">
        <div v-if="modal.show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div
                class="bg-white dark:bg-[#18181c] rounded-lg p-5 md:p-6 w-full border border-slate-200 dark:border-white/[0.09] shadow-xl max-h-[90vh] flex flex-col"
                :class="modal.mode === 'custom_ui' ? 'max-w-xl' : (modal.mode === 'info' ? 'max-w-lg' : 'max-w-sm')"
            >
                <div class="flex items-center justify-between mb-3 gap-2">
                    <h3 class="text-base font-semibold text-slate-900 dark:text-white break-words">{{ modalTitle }}</h3>
                    <button
                        type="button"
                        @click="$emit('close')"
                        class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded shrink-0"
                    >
                        <span class="material-icons text-[18px]">close</span>
                    </button>
                </div>

                <p v-if="modalDesc" class="text-xs text-slate-500 dark:text-slate-400 mb-4 leading-relaxed">
                    {{ modalDesc }}
                </p>

                <template v-if="modal.mode === 'qrcode'">
                    <div class="flex flex-col items-center justify-center p-4 bg-slate-50 dark:bg-[#101014] border border-slate-200 dark:border-white/[0.09] rounded-lg mb-4 min-h-[252px]">
                        <div v-if="modal.loading" class="flex flex-col items-center text-slate-400">
                            <span class="material-icons animate-spin text-2xl text-[#18a058] mb-2">sync</span>
                            <span class="text-xs">{{ t('common.loading') }}</span>
                        </div>
                        <canvas v-else ref="qrCanvas" class="rounded bg-white"></canvas>
                    </div>

                    <div
                        class="text-center text-xs font-medium px-3 py-2 rounded-md border mb-4"
                        :class="qrStatusClass"
                    >
                        {{ qrStatusText }}
                    </div>

                    <div class="flex justify-end gap-2">
                        <button
                            v-if="modal.status === 'expired' || modal.error"
                            type="button"
                            @click="$emit('refresh-qr')"
                            class="ui-btn-primary text-xs py-1.5 px-3"
                        >
                            <span class="material-icons text-[15px]">refresh</span>
                            <span>{{ qrRefreshText }}</span>
                        </button>
                        <button type="button" @click="$emit('close')" class="ui-btn-secondary text-xs py-1.5 px-3">
                            {{ t('common.close') }}
                        </button>
                    </div>
                </template>

                <template v-else-if="modal.mode === 'custom_ui'">
                    <div class="flex-1 min-h-0 mb-4">
                        <iframe
                            :ref="el => registerModalFrame(el)"
                            :src="modalUiSrc"
                            sandbox="allow-scripts allow-popups"
                            :style="{ height: frameHeights['__modal__'] || modal.height || '360px' }"
                            class="w-full rounded-lg border border-slate-200 dark:border-white/[0.09] bg-transparent overflow-hidden"
                            @load="$emit('modal-frame-ready')"
                        ></iframe>
                    </div>
                    <div class="flex justify-end">
                        <button type="button" @click="$emit('close')" class="ui-btn-secondary text-xs py-1.5 px-3">
                            {{ t('common.close') }}
                        </button>
                    </div>
                </template>

                <template v-else-if="modal.mode === 'info'">
                    <div class="flex-1 overflow-y-auto space-y-3 mb-4">
                        <div
                            v-if="modal.message"
                            class="text-xs text-slate-700 dark:text-slate-200 bg-slate-50 dark:bg-[#101014] border border-slate-200 dark:border-white/[0.09] rounded-md p-3 whitespace-pre-wrap break-words"
                        >
                            {{ modal.message }}
                        </div>
                        <div v-if="Array.isArray(modal.details) && modal.details.length > 0" class="border border-slate-200 dark:border-white/[0.09] rounded-md overflow-hidden">
                            <div
                                v-for="(row, idx) in modal.details"
                                :key="idx"
                                class="flex justify-between gap-3 px-3 py-2 text-xs border-b last:border-b-0 border-slate-200 dark:border-white/[0.07]"
                            >
                                <span class="text-slate-500 dark:text-slate-400 shrink-0">{{ row.label }}</span>
                                <span class="font-mono text-slate-800 dark:text-slate-200 break-all text-right">{{ row.value }}</span>
                            </div>
                        </div>
                        <a
                            v-if="modal.linkUrl"
                            :href="modal.linkUrl"
                            target="_blank"
                            rel="noopener noreferrer"
                            class="inline-flex items-center gap-1.5 text-xs text-[#18a058] hover:underline break-all"
                        >
                            <span class="material-icons text-[14px]">open_in_new</span>
                            <span>{{ modal.linkLabel || modal.linkUrl }}</span>
                        </a>
                    </div>
                    <div class="flex justify-end">
                        <button type="button" @click="$emit('close')" class="ui-btn-secondary text-xs py-1.5 px-3">
                            {{ t('common.close') }}
                        </button>
                    </div>
                </template>
            </div>
        </div>
    </transition>
</template>

<script>
export default {
    name: 'ModuleSlotModal',
    props: {
        modal: { type: Object, required: true },
        kind: { type: String, required: true },
        moduleId: { type: String, default: '' },
        frameHeights: { type: Object, default: () => ({}) },
        t: { type: Function, required: true },
        hasTranslation: { type: Function, required: true },
        registerFrame: { type: Function, default: null }
    },
    emits: ['close', 'refresh-qr', 'modal-frame-ready'],
    computed: {
        modalTitle() {
            const slot = this.modal.slotItem;
            if (this.modal.title) return this.modal.title;
            if (slot?.title && this.hasTranslation(slot.title)) return this.t(slot.title);
            if (slot?.alt_title && this.hasTranslation(slot.alt_title)) return this.t(slot.alt_title);
            if (slot?.label && this.hasTranslation(slot.label)) return this.t(slot.label);
            if (slot?.alt_label && this.hasTranslation(slot.alt_label)) return this.t(slot.alt_label);
            return slot?.key || this.t('common.details', 'Details');
        },
        modalDesc() {
            const slot = this.modal.slotItem;
            if (this.modal.desc) return this.modal.desc;
            if (slot?.desc && this.hasTranslation(slot.desc)) return this.t(slot.desc);
            if (slot?.alt_desc && this.hasTranslation(slot.alt_desc)) return this.t(slot.alt_desc);
            if (this.modal.mode === 'qrcode') return this.t('module.action.slot_default_desc');
            return '';
        },
        qrRefreshText() {
            const slot = this.modal.slotItem;
            if (slot?.refresh_label && this.hasTranslation(slot.refresh_label)) return this.t(slot.refresh_label);
            if (slot?.alt_refresh_label && this.hasTranslation(slot.alt_refresh_label)) return this.t(slot.alt_refresh_label);
            return this.t('module.action.qr_refresh');
        },
        qrStatusText() {
            if (this.modal.error) return this.modal.error;
            return this.t('module.action.qr_status_' + this.modal.status, this.modal.status);
        },
        qrStatusClass() {
            if (this.modal.error || this.modal.status === 'expired') {
                return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900';
            }
            if (this.modal.status === 'confirmed') {
                return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900';
            }
            if (this.modal.status === 'scanned') {
                return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30';
            }
            return 'bg-slate-50 text-slate-600 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]';
        },
        modalUiSrc() {
            if (!this.moduleId || !this.modal.uiEntry) return '';
            const cleaned = String(this.modal.uiEntry).replace(/^\/+/, '');
            return `/plugins/${encodeURIComponent(this.kind)}/${encodeURIComponent(this.moduleId)}/ui/${cleaned}`;
        }
    },
    methods: {
        registerModalFrame(el) {
            if (typeof this.registerFrame === 'function') {
                this.registerFrame('__modal__', el);
            }
        }
    }
};
</script>
