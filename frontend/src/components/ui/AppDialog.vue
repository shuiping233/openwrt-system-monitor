<script setup lang="ts">
import { onUnmounted, watch } from "vue";

const props = defineProps<{ modelValue: boolean; title: string }>();
const emit = defineEmits<{ "update:modelValue": [value: boolean] }>();

const close = () => emit("update:modelValue", false);

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === "Escape") close();
};

watch(
  () => props.modelValue,
  (open) => {
    if (typeof window === "undefined") return;
    if (open) {
      window.addEventListener("keydown", onKeydown);
    } else {
      window.removeEventListener("keydown", onKeydown);
    }
  },
  { immediate: true },
);

onUnmounted(() => {
  if (typeof window !== "undefined") {
    window.removeEventListener("keydown", onKeydown);
  }
});
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4"
        @click="close"
      >
        <div
          class="bg-card rounded-xl border border-border w-full max-w-lg shadow-2xl relative max-h-[75vh] flex flex-col"
          role="dialog"
          aria-modal="true"
          @click.stop
        >
          <div class="flex justify-between items-center px-6 py-4 border-b border-border shrink-0">
            <h2 class="text-xl font-bold text-foreground">{{ title }}</h2>
            <button
              type="button"
              class="text-muted-foreground hover:text-foreground transition-colors p-1 rounded hover:bg-secondary cursor-pointer"
              title="关闭 (Esc)"
              @click="close"
            >
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M6 18L18 6M6 6l12 12"
                ></path>
              </svg>
            </button>
          </div>

          <div class="px-6 py-6 space-y-6 overflow-y-auto">
            <slot />
          </div>

          <div
            class="px-6 py-4 border-t border-border flex justify-end gap-2 bg-card/50 rounded-b-xl shrink-0"
          >
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
