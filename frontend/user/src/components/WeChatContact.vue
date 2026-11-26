<template>
  <Popover v-if="isImage">
    <PopoverTrigger as-child>
      <button type="button" :class="triggerClass">
        <WeChatIcon :class="iconClass" />
        <span :class="labelClass">{{ t('footer.wechat') }}</span>
      </button>
    </PopoverTrigger>
    <PopoverContent class="w-56 p-3 text-center">
      <p class="mb-2 text-xs font-medium text-muted-foreground">{{ t('footer.wechatQrTitle') }}</p>
      <img
        :src="imageSrc"
        :alt="t('footer.wechat')"
        class="mx-auto h-44 w-44 rounded-lg border border-border bg-white object-contain p-1"
      />
    </PopoverContent>
  </Popover>
  <div v-else :class="triggerClass">
    <WeChatIcon :class="iconClass" />
    <span :class="labelClass">{{ trimmedValue }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import WeChatIcon from './WeChatIcon.vue'
import { isWeChatImage } from '../utils/contact'
import { getImageUrl } from '../utils/image'

const props = withDefaults(
  defineProps<{
    value: string
    triggerClass?: string
    iconClass?: string
    labelClass?: string
  }>(),
  {
    triggerClass: '',
    iconClass: 'h-4 w-4 shrink-0',
    labelClass: '',
  },
)

const { t } = useI18n()

const trimmedValue = computed(() => String(props.value || '').trim())
const isImage = computed(() => isWeChatImage(trimmedValue.value))
const imageSrc = computed(() => getImageUrl(trimmedValue.value))
</script>
