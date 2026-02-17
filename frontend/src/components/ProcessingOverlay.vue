<template>
  <Transition name="fade">
    <div
      v-if="loading"
      class="fixed inset-0 bg-white/90 z-[60] flex flex-col items-center justify-center text-center"
    >
      <div class="relative w-20 h-20 mb-4">
        <div
          class="absolute inset-0 border-4 border-gray-200 rounded-full"
        ></div>
        <div
          class="absolute inset-0 border-4 border-teal-600 rounded-full border-t-transparent animate-spin"
        ></div>
      </div>
      <h3 class="text-xl font-bold text-gray-800 animate-pulse">
        Memproses Transaksi...
      </h3>
      <p class="text-gray-500">Mohon tunggu sebentar</p>
    </div>
  </Transition>
</template>

<script setup>
import { storeToRefs } from "pinia";
import { useCartStore } from "@/stores";

const cartStore = useCartStore();
const { loading } = storeToRefs(cartStore);
</script>
