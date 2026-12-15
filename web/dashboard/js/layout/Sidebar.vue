<template>
    <aside
        class="fixed md:static inset-y-0 left-0 z-30 bg-white dark:bg-[#18181c] text-zinc-700 dark:text-zinc-200 flex flex-col border-r border-zinc-200 dark:border-white/[0.09] transition-all duration-200 transform md:transform-none select-none"
        :class="[
            isOpen ? 'translate-x-0' : '-translate-x-full md:translate-x-0',
            isCollapsed ? 'w-16' : 'w-60'
        ]"
    >
        <div class="h-14 flex items-center justify-between px-4 relative overflow-hidden whitespace-nowrap">
            <div class="flex items-center justify-center flex-1 overflow-hidden">
                <span
                    v-if="!isCollapsed"
                    class="text-[18px] font-bold tracking-tight text-[#18a058] dark:text-[#63e2b7] truncate"
                >
                    {{ serverName }}
                </span>
                <span
                    v-else
                    class="text-[16px] font-bold tracking-tight text-[#18a058] dark:text-[#63e2b7]"
                >
                    {{ (serverName || 'U').charAt(0).toUpperCase() }}
                </span>
            </div>

            <button
                @click="$emit('toggle-collapse')"
                class="hidden md:flex items-center justify-center w-6 h-6 rounded-md text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-100 hover:bg-zinc-100 dark:hover:bg-white/[0.08] transition-colors focus:outline-none flex-shrink-0"
                :class="isCollapsed ? 'ml-0' : 'ml-1'"
            >
                <span class="material-icons-outlined text-[18px]">{{ isCollapsed ? 'chevron_right' : 'chevron_left' }}</span>
            </button>
        </div>

        <nav class="flex-1 overflow-y-auto py-2 px-3 space-y-1 overflow-x-hidden">
            <template v-for="(grp, gIdx) in groupedMenu" :key="grp.key">
                <div v-if="gIdx > 0" class="my-3 mx-2 border-t border-zinc-200 dark:border-white/[0.09]"></div>

                <div class="space-y-1">
                    <a
                        v-for="item in grp.items"
                        :key="item.id"
                        :href="tabHref(item.id)"
                        @click="onNavClick($event, item.id)"
                        :class="[
                            'group flex items-center px-3.5 py-2.5 text-[14px] font-normal rounded-lg transition-colors',
                            currentTab === item.id
                                ? 'bg-[#18a058]/10 text-[#18a058] dark:bg-[#63e2b7]/[0.15] dark:text-[#63e2b7] font-medium'
                                : 'text-zinc-600 dark:text-zinc-300/80 hover:bg-zinc-100 dark:hover:bg-white/[0.06] hover:text-zinc-900 dark:hover:text-zinc-100',
                            isCollapsed ? 'justify-center px-0' : ''
                        ]"
                        :title="isCollapsed ? t(item.label) : ''"
                    >
                        <span
                            :class="[
                                'material-icons-outlined flex-shrink-0 text-[20px] leading-none',
                                currentTab === item.id
                                    ? 'text-[#18a058] dark:text-[#63e2b7]'
                                    : 'text-zinc-400 dark:text-zinc-400/80 group-hover:text-zinc-700 dark:group-hover:text-zinc-200',
                                isCollapsed ? '' : 'mr-3'
                            ]"
                        >
                            {{ item.icon }}
                        </span>
                        <span v-if="!isCollapsed" class="truncate">{{ t(item.label) }}</span>
                    </a>
                </div>
            </template>
        </nav>

        <div class="p-3 border-t border-zinc-200 dark:border-white/[0.09] space-y-1">
            <a
                :href="tabHref('user_settings')"
                @click="onNavClick($event, 'user_settings')"
                class="w-full flex items-center p-2 rounded-lg hover:bg-zinc-100 dark:hover:bg-white/[0.06] transition-colors text-left"
                :class="[
                    isCollapsed ? 'justify-center' : '',
                    currentTab === 'user_settings' ? 'bg-[#18a058]/10 dark:bg-[#63e2b7]/[0.15]' : ''
                ]"
                :title="t('menu.user_settings')"
            >
                <div class="w-8 h-8 rounded-lg bg-zinc-100 dark:bg-[#28282e] border border-zinc-200 dark:border-white/[0.08] text-[#18a058] dark:text-[#63e2b7] flex items-center justify-center text-xs font-bold flex-shrink-0">
                    {{ ((user.nickname || user.username || '?').charAt(0)).toUpperCase() }}
                </div>
                <div v-if="!isCollapsed" class="ml-2.5 overflow-hidden flex-1">
                    <p class="text-xs font-semibold text-zinc-900 dark:text-zinc-100 truncate">{{ user.nickname || user.username }}</p>
                    <p class="text-[11px] font-mono text-zinc-400 dark:text-zinc-500 truncate">{{ user.role_name }}</p>
                </div>
                <span v-if="!isCollapsed" class="material-icons-outlined text-zinc-400 text-[16px]">tune</span>
            </a>

            <button
                @click="$emit('logout')"
                class="w-full flex items-center px-3 py-2 text-xs font-medium text-[#d03050] dark:text-[#e88080] rounded-lg hover:bg-rose-50 dark:hover:bg-[#e88080]/10 transition-colors"
                :class="{'justify-center': isCollapsed}"
                :title="isCollapsed ? t('common.logout') : ''"
            >
                <span class="material-icons-outlined text-[17px]" :class="{'mr-2.5': !isCollapsed}">logout</span>
                <span v-if="!isCollapsed">{{ t('common.logout') }}</span>
            </button>
        </div>
    </aside>
</template>

<script>
import { buildDashboardPath, defaultSubtabFor } from '../utils/router.js';

const GROUP_ORDER = ['admin', 'personal'];

export default {
    props: {
        serverName: String,
        user: Object,
        menu: Array,
        currentTab: String,
        t: Function,
        isOpen: Boolean,
        isCollapsed: Boolean
    },
    emits: ['update:tab', 'logout', 'toggle-collapse', 'close-mobile'],
    computed: {
        groupedMenu() {
            const list = Array.isArray(this.menu) ? this.menu : [];
            const buckets = {};
            list.forEach(item => {
                const key = item.group || 'admin';
                if (!buckets[key]) buckets[key] = [];
                buckets[key].push(item);
            });
            const keys = GROUP_ORDER.filter(k => buckets[k]?.length > 0)
                .concat(Object.keys(buckets).filter(k => !GROUP_ORDER.includes(k) && buckets[k]?.length > 0));
            return keys.map(key => ({ key, items: buckets[key] }));
        }
    },
    methods: {
        tabHref(tabId) {
            return buildDashboardPath(tabId, defaultSubtabFor(tabId));
        },
        onNavClick(event, tabId) {
            if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
                return;
            }
            event.preventDefault();
            this.$emit('update:tab', tabId);
        }
    }
};
</script>
