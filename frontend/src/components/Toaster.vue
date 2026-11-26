<script setup lang="ts">
import { useToast } from "../composables/useToast";

const { list, removeToast } = useToast();
</script>

<template>
  <div class="fixed bottom-5 right-5 z-50 flex flex-col gap-3 pointer-events-none">
    <TransitionGroup name="toast" tag="div" class="flex flex-col gap-3">
      <div
        v-for="item in list"
        :key="item.id"
        :class="[
          'pointer-events-auto bg-card border border-border shadow-lg rounded-lg p-4 flex items-center min-w-75 max-w-md cursor-pointer transition-all',
          {
            'border-l-4 border-l-success': item.type === 'success',
            'border-l-4 border-l-destructive-soft': item.type === 'error',
          },
        ]"
        @click="removeToast(item.id)"
      >
        <div class="mr-3 shrink-0">
          <svg
            v-if="item.type === 'success'"
            class="w-5 h-5 text-success"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M5 13l4 4L19 7"
            ></path>
          </svg>
          <svg
            v-else
            class="w-5 h-5 text-destructive-soft"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            ></path>
          </svg>
        </div>

        <div class="flex-1">
          <p class="text-sm font-medium text-foreground">{{ item.message }}</p>
        </div>

        <button
          type="button"
          class="ml-2 text-muted-foreground hover:text-foreground cursor-pointer"
          @click.stop="removeToast(item.id)"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            ></path>
          </svg>
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>
