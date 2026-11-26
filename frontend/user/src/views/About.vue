<template>
  <div
    class="min-h-screen bg-background pb-16 pt-24 text-foreground">
    <div class="container mx-auto px-4 max-w-4xl">
      <div class="mb-6">
        <h1 class="text-[28px] font-bold tracking-tight md:text-[40px]">{{ heroTitle }}</h1>
        <p
          class="mt-2 max-w-2xl text-[17px] leading-relaxed text-muted-foreground">
          {{ heroSubtitle }}
        </p>
      </div>

      <div v-if="hasIntroduction || hasServices || hasContact" class="theme-float rounded-[22px] bg-card p-5 md:rounded-[28px] md:p-10">

        <div v-if="hasIntroduction" class="mb-10">
          <p class="text-muted-foreground text-lg leading-relaxed whitespace-pre-line">
            {{ introductionText }}
          </p>
        </div>

        <div v-if="hasServices" class="mb-10">
          <h2 v-if="servicesTitle" class="mb-4 text-[17px] font-bold">
            {{ servicesTitle }}
          </h2>
          <div class="grid grid-cols-1 gap-2 md:grid-cols-2">
            <div
              v-for="(service, index) in serviceItems"
              :key="`about-service-${index}`"
              class="flex items-start gap-3 rounded-2xl bg-secondary/60 p-4">
              <Check class="mt-0.5 h-5 w-5 shrink-0" :stroke-width="2.5" />
              <span class="text-muted-foreground">{{ service }}</span>
            </div>
          </div>
        </div>

        <div v-if="hasContact">
          <h2 v-if="contactTitle" class="mb-4 text-[17px] font-bold">
            {{ contactTitle }}
          </h2>
          <p v-if="contactText" class="text-muted-foreground mb-8 whitespace-pre-line">
            {{ contactText }}
          </p>
          <div v-if="hasContactLinks" class="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <a v-if="contactConfig?.telegram" :href="contactConfig.telegram" target="_blank" rel="noopener noreferrer"
              class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground transition-colors hover:bg-foreground hover:text-background">
              <svg class="w-6 h-6 text-sky-500" fill="currentColor" viewBox="0 0 24 24">
                <path
                  d="M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12S18.627 0 12 0zm5.894 8.221l-1.97 9.28c-.145.658-.537.818-1.084.508l-3-2.21-1.446 1.394c-.14.18-.357.295-.6.295-.002 0-.003 0-.005 0l.213-3.054 5.56-5.022c.24-.213-.054-.334-.373-.121l-6.869 4.326-2.96-.924c-.64-.203-.658-.64.135-.954l11.566-4.458c.538-.196 1.006.128.832.941z" />
              </svg>
              <span class="font-semibold">Telegram</span>
            </a>
            <a v-if="contactConfig?.whatsapp" :href="contactConfig.whatsapp" target="_blank" rel="noopener noreferrer"
              class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground transition-colors hover:bg-foreground hover:text-background">
              <WhatsAppIcon class="w-6 h-6 text-emerald-500" />
              <span class="font-semibold">WhatsApp</span>
            </a>
            <WeChatContact
              v-if="contactConfig?.wechat"
              :value="contactConfig.wechat"
              trigger-class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground transition-colors hover:bg-foreground hover:text-background"
              icon-class="h-6 w-6 shrink-0"
              label-class="font-semibold"
            />
            <a v-if="contactConfig?.email" :href="`mailto:${contactConfig.email}`"
              class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground transition-colors hover:bg-foreground hover:text-background">
              <Mail class="w-6 h-6 text-amber-500" />
              <span class="font-semibold">{{ t('footer.email') }}</span>
            </a>
            <a v-if="contactConfig?.support_url" :href="contactConfig.support_url"
              :target="contactConfig.support_url.startsWith('https://') ? '_blank' : undefined" rel="noopener noreferrer"
              class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground transition-colors hover:bg-foreground hover:text-background">
              <Headphones class="w-6 h-6 text-violet-500" />
              <span class="font-semibold">{{ t('footer.supportUrl') }}</span>
            </a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Check, Mail, Headphones } from 'lucide-vue-next'
import { useAbout } from '../composables/useAbout'
import WeChatContact from '../components/WeChatContact.vue'
import WhatsAppIcon from '../components/WhatsAppIcon.vue'

const { t } = useI18n()

const {
  contactConfig, heroTitle, heroSubtitle, introductionText, servicesTitle, contactTitle, contactText,
  serviceItems, hasIntroduction, hasServices, hasContactLinks, hasContact,
} = useAbout()
</script>
