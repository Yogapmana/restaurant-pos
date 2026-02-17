<template>
  <div
    aria-live="polite"
    class="fixed top-4 right-4 z-50 flex flex-col gap-2 pointer-events-none"
  >
    <TransitionGroup name="list">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        :class="[
          'pointer-events-auto px-4 py-3 rounded-lg shadow-lg flex items-center gap-3 min-w-[300px] border-l-4 transform transition-all',
          toast.type === 'success'
            ? 'bg-white border-teal-500 text-gray-800'
            : 'bg-white border-red-500 text-gray-800',
        ]"
        role="alert"
      >
        <i
          :class="[
            'fa-solid text-lg',
            toast.type === 'success'
              ? 'fa-circle-check text-teal-500'
              : 'fa-circle-exclamation text-red-500',
          ]"
        ></i>
        <div class="flex-grow">
          <p class="text-sm font-medium">{{ toast.message }}</p>
        </div>
        <button
          @click="toastStore.removeToast(toast.id)"
          class="text-gray-400 hover:text-gray-600"
        >
          <i class="fa-solid fa-times"></i>
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup>
import { storeToRefs } from "pinia";
import { useToastStore } from "@/stores";

const toastStore = useToastStore();
const { toasts } = storeToRefs(toastStore);
</script>
