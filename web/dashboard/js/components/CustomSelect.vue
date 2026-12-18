<template>
    <div class="relative inline-block text-left w-full" ref="dropdown">
        <n-select
            v-if="variant === 'default'"
            :value="modelValue"
            @update:value="$emit('update:modelValue', $event)"
            :options="normalizedOptions"
            :multiple="multiple"
            :filterable="filterable"
            :clearable="clearable"
            :placeholder="placeholder || undefined"
            :disabled="disabled"
            :consistent-menu-width="false"
        />

        <template v-else>
            <n-button
                quaternary
                size="small"
                :disabled="disabled"
                @click="!disabled && toggle()"
            >
                <template #icon>
                    <span class="material-icons-outlined text-[18px]">language</span>
                </template>
            </n-button>

            <div
                v-if="isOpen"
                class="absolute right-0 origin-top-right z-[100] mt-1 bg-white dark:bg-[#222227] rounded-lg py-1 text-sm overflow-auto focus:outline-none max-h-60 min-w-full w-max max-w-xs border border-zinc-200 dark:border-white/[0.09] shadow-lg"
            >
                <ul tabindex="-1" role="listbox">
                    <li
                        v-for="option in normalizedOptions"
                        :key="option.value"
                        @click="select(option)"
                        class="text-zinc-800 dark:text-zinc-200 cursor-pointer select-none relative py-1.5 pl-3 pr-9 hover:bg-zinc-100 dark:hover:bg-white/[0.06] transition-colors"
                        role="option"
                    >
                        <span :class="['block truncate', isSelected(option) ? 'font-semibold text-[#18a058] dark:text-[#63e2b7]' : 'font-normal']">
                            {{ option.label }}
                        </span>
                        <span v-if="isSelected(option)" class="text-[#18a058] dark:text-[#63e2b7] absolute inset-y-0 right-0 flex items-center pr-3">
                            <span class="material-icons text-[16px]">check</span>
                        </span>
                    </li>
                </ul>
            </div>
        </template>
    </div>
</template>

<script>
export default {
    props: {
        modelValue: [String, Number, Boolean, Array],
        options: {
            type: Array,
            default: () => []
        },
        multiple: {
            type: Boolean,
            default: false
        },
        filterable: {
            type: Boolean,
            default: false
        },
        clearable: {
            type: Boolean,
            default: false
        },
        placeholder: {
            type: String,
            default: ''
        },
        variant: {
            type: String,
            default: 'default'
        },
        disabled: {
            type: Boolean,
            default: false
        }
    },
    emits: ['update:modelValue'],
    data() {
        return {
            isOpen: false
        };
    },
    computed: {
        normalizedOptions() {
            return this.options.map(opt => {
                if (typeof opt === 'object' && opt !== null && 'value' in opt) {
                    return opt;
                }
                return { label: String(opt), value: opt };
            });
        }
    },
    methods: {
        toggle() {
            if (this.disabled) return;
            this.isOpen = !this.isOpen;
        },
        select(option) {
            this.$emit('update:modelValue', option.value);
            this.isOpen = false;
        },
        isSelected(option) {
            return option.value === this.modelValue;
        },
        handleClickOutside(event) {
            if (this.$refs.dropdown && !this.$refs.dropdown.contains(event.target)) {
                this.isOpen = false;
            }
        }
    },
    mounted() {
        document.addEventListener('click', this.handleClickOutside);
    },
    unmounted() {
        document.removeEventListener('click', this.handleClickOutside);
    }
};
</script>
