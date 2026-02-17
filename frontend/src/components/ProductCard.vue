<template>
  <article
    @click="handleClick"
    @keydown.enter="handleClick"
    tabindex="0"
    :class="[
      'bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden cursor-pointer hover:-translate-y-1 hover:shadow-lg focus:ring-2 focus:ring-teal-500 focus:outline-none transition-all duration-300 group flex flex-col h-full relative',
      { 'opacity-60 cursor-not-allowed': product.stock === 0 },
    ]"
  >
    <!-- Image/Icon Area -->
    <div class="aspect-[4/3] bg-gray-100 relative overflow-hidden">
      <!-- Decorative Icon Background -->
      <div
        class="absolute inset-0 flex items-center justify-center opacity-10 transform group-hover:scale-110 transition-transform duration-500"
      >
        <i
          :class="[
            getCategoryIcon(categoryName),
            'text-8xl',
            getCategoryColor(categoryName),
          ]"
        ></i>
      </div>

      <!-- Main Icon -->
      <div class="absolute inset-0 flex items-center justify-center">
        <div
          :class="[
            'w-14 h-14 rounded-full flex items-center justify-center shadow-inner mb-2 bg-white',
            getCategoryColor(categoryName),
          ]"
        >
          <i :class="[getCategoryIcon(categoryName), 'text-2xl']"></i>
        </div>
      </div>

      <!-- Stock Badges -->
      <span
        v-if="product.stock === 0"
        class="absolute inset-0 bg-gray-900/60 backdrop-blur-[1px] flex items-center justify-center z-10"
      >
        <span
          class="bg-red-500 text-white text-xs font-bold px-3 py-1 rounded shadow-md tracking-wider"
          >HABIS</span
        >
      </span>
      <span
        v-else-if="product.stock <= 5"
        class="absolute top-2 right-2 bg-orange-100 text-orange-700 text-[10px] font-bold px-2 py-1 rounded-md border border-orange-200 shadow-sm z-10 animate-pulse"
      >
        Sisa {{ product.stock }}
      </span>
    </div>

    <!-- Product Info -->
    <div class="p-4 flex flex-col flex-grow justify-between">
      <div>
        <div class="flex justify-between items-start mb-1">
          <span
            class="text-[10px] font-bold uppercase tracking-wider text-gray-400"
          >
            {{ categoryName }}
          </span>
        </div>
        <h3
          class="font-bold text-gray-800 leading-tight mb-2 group-hover:text-teal-700 transition-colors"
        >
          {{ product.name }}
        </h3>
      </div>
      <div class="flex items-center justify-between mt-2">
        <p class="text-teal-700 font-bold text-lg tracking-tight">
          {{ formatCurrency(product.price) }}
        </p>
        <button
          class="w-8 h-8 rounded-full bg-gray-100 text-gray-600 flex items-center justify-center group-hover:bg-teal-500 group-hover:text-white transition-colors shadow-sm"
          aria-label="Tambah ke keranjang"
          :disabled="product.stock === 0"
        >
          <i class="fa-solid fa-plus"></i>
        </button>
      </div>
    </div>
  </article>
</template>

<script setup>
import { computed } from "vue";
import { storeToRefs } from "pinia";
import { useProductStore } from "@/stores";
import {
  formatCurrency,
  getCategoryIcon,
  getCategoryColor,
} from "@/utils/helpers";

const props = defineProps({
  product: {
    type: Object,
    required: true,
  },
});

const emit = defineEmits(["add-to-cart"]);

const productStore = useProductStore();
const { categories } = storeToRefs(productStore);

const categoryName = computed(() => {
  const category = categories.value.find(
    (c) => c.id === props.product.category_id
  );
  return category?.name || "Lainnya";
});

function handleClick() {
  if (props.product.stock > 0) {
    emit("add-to-cart", props.product);
  }
}
</script>
