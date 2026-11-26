<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="mx-auto w-full max-w-4xl px-4 sm:px-6">
      <div class="mb-7 border-b pb-5">
        <h1 class="text-[28px] font-bold tracking-[-0.03em] md:text-[38px]">{{ heroTitle }}</h1>
        <p class="mt-2 max-w-2xl text-base leading-relaxed text-muted-foreground">
          {{ heroSubtitle }}
        </p>
      </div>

      <div v-if="hasIntroduction || hasServices || hasContact" class="atelier-card space-y-9 rounded-[16px] bg-card p-6 md:p-10">
        <section v-if="hasIntroduction">
          <p class="whitespace-pre-line text-base leading-relaxed text-muted-foreground md:text-[17px]">
            {{ introductionText }}
          </p>
        </section>

        <section v-if="hasServices" class="border-t pt-8">
          <h2 v-if="servicesTitle" class="mb-4 text-base font-bold tracking-[-0.015em]">
            {{ servicesTitle }}
          </h2>
          <div class="grid grid-cols-1 gap-2.5 md:grid-cols-2">
            <div
              v-for="(service, index) in serviceItems"
              :key="`at-about-service-${index}`"
              class="flex items-start gap-3 rounded-[14px] border bg-background p-4"
            >
              <span class="mt-0.5 grid h-5 w-5 shrink-0 place-items-center rounded-full bg-success-soft text-success">
                <Check class="h-3 w-3" :stroke-width="2.8" />
              </span>
              <span class="text-sm leading-relaxed text-muted-foreground">{{ service }}</span>
            </div>
          </div>
        </section>

        <section v-if="hasContact" class="border-t pt-8">
          <h2 v-if="contactTitle" class="mb-3 text-base font-bold tracking-[-0.015em]">
            {{ contactTitle }}
          </h2>
          <p v-if="contactText" class="mb-6 whitespace-pre-line text-sm leading-relaxed text-muted-foreground">
            {{ contactText }}
          </p>
          <div v-if="hasContactLinks" class="flex flex-wrap gap-2.5">
            <a
              v-if="contactConfig?.telegram"
              :href="contactConfig.telegram"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex h-11 items-center gap-2.5 rounded-full border bg-background px-5 text-sm font-semibold text-foreground transition-colors hover:border-primary hover:bg-primary hover:text-primary-foreground"
            >
              <Send class="h-4 w-4" />
              <span>Telegram</span>
            </a>
            <div
              v-if="contactConfig?.whatsapp"
              class="inline-flex h-11 items-center gap-2.5 rounded-full border bg-background px-5 text-sm font-semibold text-foreground"
            >
              <svg class="h-4 w-4 shrink-0" fill="none" viewBox="0 0 48 48" aria-hidden="true">
                <path fill-rule="evenodd" clip-rule="evenodd" d="M32.8 18.003 32.5 18C25.732 18 20 22.798 20 29c0 1.007.151 1.976.433 2.894A18 18 0 0 1 18.5 32c-1.809 0-3.54-.274-5.137-.775-.394-.123-1.828.696-3.039 1.389-.927.53-1.724.986-1.824.886-.094-.094.169-.718.476-1.448.446-1.06.986-2.346.664-2.552C6.21 27.305 4 23.866 4 20c0-6.627 6.492-12 14.5-12 7.186 0 13.151 4.326 14.3 10.003M16 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0m7 2a2 2 0 1 0 0-4 2 2 0 0 0 0 4" fill="#6bb657"/>
                <path fill-rule="evenodd" clip-rule="evenodd" d="M44 29c0 3.362-1.908 6.336-4.833 8.149-.13.08.169.858.446 1.583.237.618.459 1.196.387 1.268-.075.075-.802-.327-1.571-.752-.829-.458-1.706-.942-1.871-.888-1.262.413-2.63.64-4.058.64C26.149 39 21 34.523 21 29s5.149-10 11.5-10S44 23.477 44 29m-6-3.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0M28.5 27a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3" fill="#6bb657"/>
              </svg>
              <span>{{ contactConfig.whatsapp }}</span>
            </div>
            <a
              v-if="contactConfig?.email"
              :href="`mailto:${contactConfig.email}`"
              class="inline-flex h-11 items-center gap-2.5 rounded-full border bg-background px-5 text-sm font-semibold text-foreground transition-colors hover:border-primary hover:bg-primary hover:text-primary-foreground"
            >
              <Mail class="h-4 w-4" />
              <span>{{ t('footer.email') }}</span>
            </a>
            <a
              v-if="contactConfig?.support_url"
              :href="contactConfig.support_url"
              :target="contactConfig.support_url.startsWith('https://') ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="inline-flex h-11 items-center gap-2.5 rounded-full border bg-background px-5 text-sm font-semibold text-foreground transition-colors hover:border-primary hover:bg-primary hover:text-primary-foreground"
            >
              <Headphones class="h-4 w-4" />
              <span>{{ t('footer.supportUrl') }}</span>
            </a>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Check, Headphones, Mail, Send } from 'lucide-vue-next'
import { useAbout } from '../../composables/useAbout'

const { t } = useI18n()

const {
  contactConfig, heroTitle, heroSubtitle, introductionText, servicesTitle, contactTitle, contactText,
  serviceItems, hasIntroduction, hasServices, hasContactLinks, hasContact,
} = useAbout()
</script>
