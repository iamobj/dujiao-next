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
            <div v-if="contactConfig?.whatsapp"
              class="flex items-center justify-center gap-3 rounded-2xl bg-secondary px-6 py-4 text-foreground">
              <svg class="h-6 w-6 shrink-0" fill="none" viewBox="0 0 48 48" aria-hidden="true">
                <path fill-rule="evenodd" clip-rule="evenodd" d="M32.8 18.003 32.5 18C25.732 18 20 22.798 20 29c0 1.007.151 1.976.433 2.894A18 18 0 0 1 18.5 32c-1.809 0-3.54-.274-5.137-.775-.394-.123-1.828.696-3.039 1.389-.927.53-1.724.986-1.824.886-.094-.094.169-.718.476-1.448.446-1.06.986-2.346.664-2.552C6.21 27.305 4 23.866 4 20c0-6.627 6.492-12 14.5-12 7.186 0 13.151 4.326 14.3 10.003M16 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0m7 2a2 2 0 1 0 0-4 2 2 0 0 0 0 4" fill="#6bb657"/>
                <path fill-rule="evenodd" clip-rule="evenodd" d="M44 29c0 3.362-1.908 6.336-4.833 8.149-.13.08.169.858.446 1.583.237.618.459 1.196.387 1.268-.075.075-.802-.327-1.571-.752-.829-.458-1.706-.942-1.871-.888-1.262.413-2.63.64-4.058.64C26.149 39 21 34.523 21 29s5.149-10 11.5-10S44 23.477 44 29m-6-3.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0M28.5 27a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3" fill="#6bb657"/>
              </svg>
              <span class="font-semibold">{{ contactConfig.whatsapp }}</span>
            </div>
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

const { t } = useI18n()

const {
  contactConfig, heroTitle, heroSubtitle, introductionText, servicesTitle, contactTitle, contactText,
  serviceItems, hasIntroduction, hasServices, hasContactLinks, hasContact,
} = useAbout()
</script>
