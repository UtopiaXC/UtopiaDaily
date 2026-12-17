import QRCode from 'qrcode';
import http, { formatAPIError } from './http.js';

export function parseSeparatedValue(raw, sep) {
    const text = String(raw || '').trim();
    if (!sep) {
        return { rawVal: text, label: '' };
    }
    const idx = text.indexOf(sep);
    if (idx < 0) {
        return { rawVal: text, label: '' };
    }
    return {
        rawVal: text.slice(0, idx).trim(),
        label: text.slice(idx + sep.length).trim()
    };
}

export function formatSeparatedValue(rawVal, label, sep) {
    const cleanRaw = String(rawVal || '').trim();
    const cleanLabel = String(label || '').trim();
    if (!sep || !cleanLabel) return cleanRaw;
    return `${cleanRaw}${sep}${cleanLabel}`;
}

export function createModuleSlotsMixin(moduleKind) {
    return {
        data() {
            return {
                slotModal: {
                    show: false,
                    mode: 'qrcode',
                    slotItem: null,
                    loading: false,
                    qrcodeKey: '',
                    status: 'waiting',
                    error: '',
                    uiEntry: '',
                    height: '360px',
                    title: '',
                    desc: '',
                    message: '',
                    details: [],
                    linkUrl: '',
                    linkLabel: ''
                },
                slotPollTimer: null,
                slotPolling: false,
                slotRunning: {},
                slotFrameHeights: {},
                slotFrameRefs: {}
            };
        },
        mounted() {
            this._boundSlotMessageHandler = (e) => this.handleSlotFrameMessage(e);
            window.addEventListener('message', this._boundSlotMessageHandler);
        },
        beforeUnmount() {
            this.stopSlotPoll();
            if (this._boundSlotMessageHandler) {
                window.removeEventListener('message', this._boundSlotMessageHandler);
            }
        },
        methods: {
            getSlotsFor(slotName) {
                const list = this.moduleDetail?.slots || this.moduleDetail?.actions || [];
                return list.filter(item => (item.slot || 'header') === slotName);
            },
            registerSlotFrame(key, el) {
                if (el) {
                    this.slotFrameRefs[key] = el;
                } else {
                    delete this.slotFrameRefs[key];
                }
            },
            getSafeConfigForFrame() {
                const out = {};
                (this.moduleDetail?.config || []).forEach(f => {
                    if (f.secret) return;
                    out[f.key] = this.formValues[f.key];
                });
                return out;
            },
            notifyAllSlotFrames() {
                const isDark = document.documentElement.classList.contains('dark');
                const safeCfg = this.getSafeConfigForFrame();
                Object.entries(this.slotFrameRefs).forEach(([slotKey, frame]) => {
                    if (!frame || !frame.contentWindow) return;
                    try {
                        frame.contentWindow.postMessage({
                            type: 'utopia:slot-init',
                            payload: {
                                moduleId: this.selectedModule?.module_id || '',
                                kind: moduleKind,
                                slotKey,
                                config: safeCfg,
                                locale: this.currentLocale || 'zh_CN',
                                darkMode: isDark
                            }
                        }, '*');
                    } catch {
                        // ignore detached frames
                    }
                });
            },
            findSlotKeyByWindow(win) {
                if (!win) return '';
                for (const [k, el] of Object.entries(this.slotFrameRefs)) {
                    if (el && el.contentWindow === win) {
                        return k;
                    }
                }
                return '';
            },
            async handleSlotFrameMessage(event) {
                const slotKey = this.findSlotKeyByWindow(event.source);
                if (!slotKey || !event.data || typeof event.data !== 'object') return;
                const { type, payload } = event.data;
                if (type === 'utopia:slot-ready') {
                    this.notifyAllSlotFrames();
                    return;
                }
                if (type === 'utopia:slot-resize') {
                    const rawH = Number(payload?.height || 0);
                    if (rawH >= 60 && rawH <= 900) {
                        this.slotFrameHeights[slotKey] = `${Math.round(rawH)}px`;
                    }
                    return;
                }
                if (type === 'utopia:slot-toast') {
                    this.showToast(String(payload?.message || ''), payload?.level || 'info');
                    return;
                }
                if (type === 'utopia:slot-close') {
                    this.closeSlotModal();
                    return;
                }
                if (type === 'utopia:slot-patch-config') {
                    this.applySlotConfigPatch(payload?.patch || payload || {});
                    return;
                }
                if (type === 'utopia:slot-action') {
                    const requestId = payload?.requestId || '';
                    const actionKey = String(payload?.action || '').trim();
                    const actionPayload = payload?.payload || {};
                    try {
                        const res = await this.invokeModuleAction(actionKey, actionPayload);
                        if (res?.config_patch) {
                            this.applySlotConfigPatch(res.config_patch, true);
                        }
                        event.source.postMessage({
                            type: 'utopia:slot-action-result',
                            payload: { requestId, ok: true, data: res }
                        }, '*');
                    } catch (err) {
                        event.source.postMessage({
                            type: 'utopia:slot-action-result',
                            payload: { requestId, ok: false, error: formatAPIError(err, this.t) }
                        }, '*');
                    }
                }
            },
            async invokeModuleAction(actionKey, payload = {}) {
                if (!this.selectedModule) return {};
                const res = await http.post(
                    `/api/dashboard/${moduleKind}/modules/${encodeURIComponent(this.selectedModule.module_id)}/actions/${encodeURIComponent(actionKey)}`,
                    {
                        config: this.buildConfigPayload(),
                        payload
                    }
                );
                return res?.data || {};
            },
            applySlotConfigPatch(patch, alreadySaved = false) {
                if (!patch || typeof patch !== 'object') return;
                if (alreadySaved) {
                    const prevHydrating = this.hydrating;
                    this.hydrating = true;
                    Object.entries(patch).forEach(([k, v]) => {
                        this.formValues[k] = v;
                    });
                    this.$nextTick(() => {
                        this.hydrating = prevHydrating;
                        this.configSaveStatus = 'saved';
                        this.notifyAllSlotFrames();
                    });
                    return;
                }
                Object.entries(patch).forEach(([k, v]) => {
                    this.formValues[k] = v;
                });
                this.notifyAllSlotFrames();
            },
            mergeArrayFieldValues(fieldKey, items, displaySep = '') {
                const current = Array.isArray(this.formValues[fieldKey]) ? [...this.formValues[fieldKey]] : [];
                if (!displaySep) {
                    const existing = new Set(current.map(v => String(v)));
                    let added = 0;
                    for (const raw of items) {
                        const s = String(raw || '').trim();
                        if (s && !existing.has(s)) {
                            existing.add(s);
                            current.push(s);
                            added++;
                        }
                    }
                    this.formValues[fieldKey] = current;
                    return current.length;
                }
                const byRaw = new Map();
                const order = [];
                for (const entry of current) {
                    const parsed = parseSeparatedValue(entry, displaySep);
                    if (!parsed.rawVal) continue;
                    if (!byRaw.has(parsed.rawVal)) order.push(parsed.rawVal);
                    byRaw.set(parsed.rawVal, parsed.label);
                }
                for (const entry of items) {
                    const parsed = parseSeparatedValue(entry, displaySep);
                    if (!parsed.rawVal) continue;
                    if (!byRaw.has(parsed.rawVal)) {
                        order.push(parsed.rawVal);
                        byRaw.set(parsed.rawVal, parsed.label);
                    } else if (!byRaw.get(parsed.rawVal) && parsed.label) {
                        byRaw.set(parsed.rawVal, parsed.label);
                    }
                }
                this.formValues[fieldKey] = order.map(r => formatSeparatedValue(r, byRaw.get(r), displaySep));
                return items.length;
            },
            async triggerSlotAction(slotItem, field = null) {
                if (!this.selectedModule || !slotItem) return;
                const mode = slotItem.result_mode || 'toast';
                if (mode === 'custom_ui' && slotItem.ui_entry) {
                    this.stopSlotPoll();
                    this.slotModal = {
                        show: true,
                        mode: 'custom_ui',
                        slotItem,
                        loading: false,
                        qrcodeKey: '',
                        status: 'waiting',
                        error: '',
                        uiEntry: slotItem.ui_entry,
                        height: slotItem.height || '380px',
                        title: '',
                        desc: '',
                        message: '',
                        details: [],
                        linkUrl: '',
                        linkLabel: ''
                    };
                    return;
                }
                if (mode === 'qrcode') {
                    this.openSlotQRModal(slotItem);
                    return;
                }

                const runKey = field ? `${field.key}:${slotItem.key}` : slotItem.key;
                const actionName = slotItem.action || slotItem.key;
                this.slotRunning[runKey] = true;
                try {
                    const res = await this.invokeModuleAction(actionName, {
                        field: field?.key || slotItem.target_field || ''
                    });
                    if (res.config_patch) {
                        this.applySlotConfigPatch(res.config_patch, true);
                    }
                    if (mode === 'merge_array') {
                        const targetKey = slotItem.target_field || field?.key;
                        const targetField = field || (this.moduleDetail?.config || []).find(f => f.key === targetKey);
                        const sep = targetField?.display_separator || '';
                        const list = Array.isArray(res.items) ? res.items : [];
                        if (!targetKey || list.length === 0) {
                            this.showToast(this.t('module.action.merge_array_empty'), 'warning');
                        } else {
                            this.mergeArrayFieldValues(targetKey, list, sep);
                            this.showToast(this.t('module.action.merge_array_ok').replace('{count}', String(list.length)), 'success');
                        }
                        return;
                    }
                    if (mode === 'modal' || res.modal) {
                        const m = res.modal || res;
                        this.slotModal = {
                            show: true,
                            mode: 'info',
                            slotItem,
                            loading: false,
                            qrcodeKey: '',
                            status: '',
                            error: '',
                            uiEntry: '',
                            height: '360px',
                            title: m.title || '',
                            desc: m.desc || '',
                            message: m.message || res.message || '',
                            details: Array.isArray(m.details) ? m.details : [],
                            linkUrl: m.url || '',
                            linkLabel: m.link_label || ''
                        };
                        return;
                    }
                    if (res.config_patch && !res.message) {
                        this.showToast(this.t('module.action.config_patched'), 'success');
                    } else if (res.message) {
                        this.showToast(res.message, 'success');
                    } else {
                        this.showToast(this.t('common.saved_success'), 'success');
                    }
                } catch (err) {
                    this.showToast(formatAPIError(err, this.t), 'error');
                } finally {
                    this.slotRunning[runKey] = false;
                }
            },
            async openSlotQRModal(slotItem) {
                this.stopSlotPoll();
                this.slotModal = {
                    show: true,
                    mode: 'qrcode',
                    slotItem,
                    loading: true,
                    qrcodeKey: '',
                    status: 'waiting',
                    error: '',
                    uiEntry: '',
                    height: '360px',
                    title: '',
                    desc: '',
                    message: '',
                    details: [],
                    linkUrl: '',
                    linkLabel: ''
                };
                await this.refreshSlotQR();
            },
            async refreshSlotQR() {
                const slotItem = this.slotModal.slotItem;
                if (!slotItem) return;
                this.stopSlotPoll();
                this.slotModal.loading = true;
                this.slotModal.status = 'waiting';
                this.slotModal.error = '';
                try {
                    const actionName = slotItem.action || slotItem.key;
                    const res = await this.invokeModuleAction(actionName, {});
                    const url = res.url || '';
                    const qrcodeKey = res.qrcode_key || '';
                    this.slotModal.qrcodeKey = qrcodeKey;
                    this.slotModal.loading = false;
                    await this.$nextTick();
                    const canvas = this.$refs.slotModalRef?.$refs?.qrCanvas;
                    if (canvas && url) {
                        await QRCode.toCanvas(canvas, url, { width: 220, margin: 2 });
                    }
                    if (slotItem.poll_action) {
                        this.slotPollTimer = setInterval(() => this.pollSlotQR(), 2000);
                    }
                } catch (err) {
                    this.slotModal.loading = false;
                    this.slotModal.error = formatAPIError(err, this.t);
                }
            },
            async pollSlotQR() {
                const slotItem = this.slotModal.slotItem;
                if (!this.slotModal.show || this.slotModal.mode !== 'qrcode' || !slotItem?.poll_action || this.slotPolling) {
                    return;
                }
                this.slotPolling = true;
                try {
                    const res = await this.invokeModuleAction(slotItem.poll_action, {
                        qrcode_key: this.slotModal.qrcodeKey
                    });
                    const status = res.status || 'waiting';
                    this.slotModal.status = status;
                    if (status === 'expired') {
                        this.stopSlotPoll();
                    } else if (status === 'confirmed') {
                        this.stopSlotPoll();
                        if (res.config_patch) {
                            this.applySlotConfigPatch(res.config_patch, true);
                        } else {
                            await this.fetchModuleDetail(this.selectedModule.module_id);
                        }
                        this.showToast(this.t('module.action.qr_status_confirmed'), 'success');
                        setTimeout(() => {
                            this.slotModal.show = false;
                        }, 600);
                    }
                } catch (err) {
                    this.slotModal.error = formatAPIError(err, this.t);
                    this.stopSlotPoll();
                } finally {
                    this.slotPolling = false;
                }
            },
            stopSlotPoll() {
                if (this.slotPollTimer) {
                    clearInterval(this.slotPollTimer);
                    this.slotPollTimer = null;
                }
                this.slotPolling = false;
            },
            closeSlotModal() {
                this.stopSlotPoll();
                this.slotModal.show = false;
            },
            parseFieldChip(field, item) {
                if (!field?.display_separator) {
                    return { rawVal: String(item ?? ''), label: '' };
                }
                return parseSeparatedValue(item, field.display_separator);
            },
            async resolveMissingFieldLabels() {
                if (!this.canEdit || !this.selectedModule) return;
                const moduleId = this.selectedModule.module_id;
                for (const field of this.moduleDetail?.config || []) {
                    if (field.type !== 'array' || !field.display_separator || !field.resolve_action) continue;
                    const list = this.formValues[field.key];
                    if (!Array.isArray(list) || list.length === 0) continue;
                    for (let i = 0; i < list.length; i++) {
                        if (this.selectedModule?.module_id !== moduleId) return;
                        const parsed = parseSeparatedValue(list[i], field.display_separator);
                        if (!parsed.rawVal || parsed.label) continue;
                        try {
                            const res = await this.invokeModuleAction(field.resolve_action, {
                                value: parsed.rawVal,
                                field: field.key
                            });
                            const resolved = String(res.item || formatSeparatedValue(parsed.rawVal, res.name, field.display_separator)).trim();
                            if (resolved && resolved !== list[i] && Array.isArray(this.formValues[field.key]) && this.formValues[field.key][i] === list[i]) {
                                this.formValues[field.key][i] = resolved;
                            }
                        } catch {
                            // keep raw value when resolution fails
                        }
                    }
                }
            },
            async addArrayItemWithField(field) {
                const key = field.key;
                const rawInput = (this.arrayDrafts[key] || '').trim();
                if (!rawInput) return;
                if (!Array.isArray(this.formValues[key])) {
                    this.formValues[key] = [];
                }
                const sep = field.display_separator || '';
                const resolveAct = field.resolve_action || '';
                if (!resolveAct) {
                    if (!this.formValues[key].includes(rawInput)) {
                        this.formValues[key].push(rawInput);
                    }
                    this.arrayDrafts[key] = '';
                    return;
                }
                const parsed = parseSeparatedValue(rawInput, sep);
                const rawVal = parsed.rawVal;
                if (!rawVal) return;
                if (this.formValues[key].some(entry => parseSeparatedValue(entry, sep).rawVal === rawVal)) {
                    this.arrayDrafts[key] = '';
                    return;
                }
                if (parsed.label) {
                    this.formValues[key].push(formatSeparatedValue(rawVal, parsed.label, sep));
                    this.arrayDrafts[key] = '';
                    return;
                }
                const runKey = `resolve:${key}`;
                this.slotRunning[runKey] = true;
                try {
                    const res = await this.invokeModuleAction(resolveAct, {
                        value: rawVal,
                        field: key
                    });
                    const nextVal = String(res.item || formatSeparatedValue(rawVal, res.name, sep) || rawVal).trim();
                    this.formValues[key].push(nextVal || rawVal);
                    if (!res.name && !res.item) {
                        this.showToast(this.t('module.action.resolve_failed').replace('{value}', rawVal), 'warning');
                    }
                } catch {
                    this.formValues[key].push(rawVal);
                    this.showToast(this.t('module.action.resolve_failed').replace('{value}', rawVal), 'warning');
                } finally {
                    this.slotRunning[runKey] = false;
                    this.arrayDrafts[key] = '';
                }
            }
        }
    };
}
