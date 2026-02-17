<template>
  <aside
    class="w-full md:w-1/3 lg:w-1/4 bg-white shadow-xl z-20 flex flex-col h-full border-l border-gray-200"
    aria-label="Keranjang Belanja"
  >
    <!-- Header -->
    <div
      class="p-5 border-b border-gray-100 bg-white flex justify-between items-center shadow-sm z-10"
    >
      <div>
        <h2 class="text-lg font-bold text-gray-800">Pesanan</h2>
        <p class="text-xs text-gray-500" v-if="!isEmpty">
          {{ totalItems }} item di keranjang
        </p>
      </div>
      <button
        v-if="!isEmpty"
        @click="confirmClearCart"
        class="text-gray-400 hover:text-red-500 hover:bg-red-50 p-2 rounded-full transition-all"
        aria-label="Hapus semua pesanan"
        title="Reset Keranjang"
      >
        <i class="fa-solid fa-trash-can"></i>
      </button>
    </div>

    <!-- Empty State -->
    <div
      v-if="isEmpty"
      class="flex-grow flex flex-col items-center justify-center p-8 text-center text-gray-400"
    >
      <div
        class="w-24 h-24 bg-gray-50 rounded-full flex items-center justify-center mb-4 border-2 border-dashed border-gray-200"
      >
        <i class="fa-solid fa-basket-shopping text-3xl text-gray-300"></i>
      </div>
      <p class="text-gray-500 font-medium">Keranjang Kosong</p>
      <p class="text-xs text-gray-400 mt-1">
        Pilih menu di sebelah kiri untuk memulai pesanan.
      </p>
    </div>

    <!-- Cart Items List -->
    <div v-else class="flex-grow overflow-y-auto p-4 space-y-3 bg-gray-50/50">
      <TransitionGroup name="list" tag="div" class="space-y-3">
        <div
          v-for="item in items"
          :key="item.product_id"
          class="flex flex-col p-3 bg-white border border-gray-100 rounded-xl shadow-sm hover:shadow-md transition-shadow"
        >
          <div class="flex justify-between items-start mb-2">
            <h4 class="font-semibold text-gray-800 text-sm leading-tight pr-2">
              {{ item.name }}
            </h4>
            <p class="font-bold text-gray-800 text-sm whitespace-nowrap">
              {{ formatCurrency(item.price * item.quantity) }}
            </p>
          </div>
          <div class="flex justify-between items-center">
            <p class="text-xs text-gray-400">
              {{ formatCurrency(item.price) }} / porsi
            </p>
            <div class="flex items-center bg-gray-100 rounded-lg p-0.5">
              <button
                @click="updateQty(item.product_id, -1)"
                aria-label="Kurangi jumlah"
                class="w-7 h-7 rounded-md bg-white text-gray-600 shadow-sm hover:text-red-500 hover:shadow transition disabled:opacity-50 flex items-center justify-center"
              >
                <i class="fa-solid fa-minus text-[10px]"></i>
              </button>
              <span class="font-bold text-sm w-8 text-center tabular-nums">{{
                item.quantity
              }}</span>
              <button
                @click="updateQty(item.product_id, 1)"
                aria-label="Tambah jumlah"
                class="w-7 h-7 rounded-md bg-white text-teal-600 shadow-sm hover:bg-teal-50 hover:shadow transition flex items-center justify-center"
              >
                <i class="fa-solid fa-plus text-[10px]"></i>
              </button>
            </div>
          </div>
        </div>
      </TransitionGroup>
    </div>

    <!-- Billing Area -->
    <div
      class="p-5 bg-white border-t border-gray-200 shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.05)]"
    >
      <div class="space-y-2 mb-4">
        <div class="flex justify-between text-sm text-gray-500">
          <span>Subtotal</span>
          <span class="font-medium text-gray-700">{{
            formatCurrency(subtotal)
          }}</span>
        </div>
        <div class="flex justify-between text-sm text-gray-500">
          <span>Pajak (11%)</span>
          <span class="font-medium text-gray-700">{{
            formatCurrency(tax)
          }}</span>
        </div>
        <div class="border-b border-dashed border-gray-200 my-2"></div>
        <div class="flex justify-between items-end">
          <span class="font-bold text-gray-800 text-lg">Total</span>
          <span class="font-bold text-2xl text-teal-700 tracking-tight">{{
            formatCurrency(total)
          }}</span>
        </div>
      </div>

      <button
        @click="openPayment"
        :disabled="isEmpty"
        class="w-full bg-teal-600 hover:bg-teal-700 disabled:bg-gray-300 disabled:cursor-not-allowed text-white py-3.5 px-4 rounded-xl font-semibold shadow-lg shadow-teal-200 transition-all transform active:scale-95 flex justify-center items-center gap-2 group"
      >
        <span>Bayar Sekarang</span>
        <i
          class="fa-solid fa-arrow-right group-hover:translate-x-1 transition-transform"
        ></i>
      </button>
    </div>
  </aside>
</template>

<script setup>
import { storeToRefs } from "pinia";
import { useCartStore, useToastStore } from "@/stores";
import { formatCurrency } from "@/utils/helpers";

const cartStore = useCartStore();
const toastStore = useToastStore();

const { items, totalItems, subtotal, tax, total, isEmpty } =
  storeToRefs(cartStore);

function updateQty(productId, change) {
  try {
    cartStore.updateQuantity(productId, change);
  } catch (err) {
    toastStore.error(err.message);
  }
}

function confirmClearCart() {
  if (confirm("Hapus semua item dari keranjang?")) {
    cartStore.clearCart();
  }
}

function openPayment() {
  if (window.openPaymentModal) {
    window.openPaymentModal();
  }
}
</script>
