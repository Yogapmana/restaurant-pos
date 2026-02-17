<template>
  <Transition name="fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="modal-title"
      @click.self="close"
    >
      <div
        class="bg-white rounded-2xl shadow-2xl max-w-md w-full transform transition-all flex flex-col overflow-hidden"
      >
        <!-- Header -->
        <div
          class="p-6 border-b border-gray-100 flex justify-between items-center bg-gray-50"
        >
          <h3 id="modal-title" class="text-lg font-bold text-gray-800">
            Konfirmasi Pembayaran
          </h3>
          <button
            @click="close"
            class="text-gray-400 hover:text-gray-600 w-8 h-8 flex items-center justify-center rounded-full hover:bg-gray-200 transition"
          >
            <i class="fa-solid fa-times"></i>
          </button>
        </div>

        <!-- Content -->
        <div class="p-6">
          <div class="text-center mb-6">
            <p class="text-gray-500 text-sm mb-1">Total yang harus dibayar</p>
            <h2 class="text-4xl font-bold text-teal-700">
              {{ formatCurrency(total) }}
            </h2>
          </div>

          <!-- Payment Methods -->
          <div class="grid grid-cols-2 gap-4 mb-6">
            <button
              @click="selectMethod('CASH')"
              :class="[
                'flex flex-col items-center justify-center p-4 border-2 rounded-xl transition group focus:ring-2 focus:outline-none',
                selectedMethod === 'CASH'
                  ? 'border-teal-500 bg-teal-50'
                  : 'border-gray-100 hover:border-teal-500 hover:bg-teal-50',
              ]"
            >
              <i
                class="fa-solid fa-money-bill-wave text-2xl text-teal-600 mb-2"
              ></i>
              <span class="font-semibold text-gray-700">Tunai</span>
            </button>

            <button
              @click="selectMethod('DEBIT')"
              :class="[
                'flex flex-col items-center justify-center p-4 border-2 rounded-xl transition group focus:ring-2 focus:outline-none',
                selectedMethod === 'DEBIT'
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-100 hover:border-blue-500 hover:bg-blue-50',
              ]"
            >
              <i
                class="fa-solid fa-credit-card text-2xl text-blue-600 mb-2"
              ></i>
              <span class="font-semibold text-gray-700">Kartu</span>
            </button>
          </div>

          <!-- Cash Input -->
          <div v-if="selectedMethod === 'CASH'" class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-2"
              >Uang Diterima</label
            >
            <input
              v-model.number="cashReceived"
              type="number"
              class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
              placeholder="Masukkan nominal..."
            />
            <p v-if="change > 0" class="mt-2 text-sm text-teal-600 font-medium">
              Kembalian: {{ formatCurrency(change) }}
            </p>
          </div>

          <!-- Card Reference Input -->
          <div
            v-if="selectedMethod === 'DEBIT' || selectedMethod === 'CREDIT'"
            class="mb-4"
          >
            <label class="block text-sm font-medium text-gray-700 mb-2"
              >Nomor Referensi</label
            >
            <input
              v-model="paymentRef"
              type="text"
              class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="Masukkan nomor referensi..."
            />
          </div>

          <!-- Submit Button -->
          <button
            @click="processPayment"
            :disabled="!canProcess || loading"
            class="w-full bg-teal-600 hover:bg-teal-700 disabled:bg-gray-300 disabled:cursor-not-allowed text-white py-3.5 px-4 rounded-xl font-semibold shadow-lg shadow-teal-200 transition-all transform active:scale-95 flex justify-center items-center gap-2"
          >
            <span v-if="loading">Memproses...</span>
            <span v-else>Proses Pembayaran</span>
            <i v-if="!loading" class="fa-solid fa-arrow-right"></i>
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { ref, computed } from "vue";
import { storeToRefs } from "pinia";
import { useCartStore, useToastStore } from "@/stores";
import { formatCurrency } from "@/utils/helpers";

const cartStore = useCartStore();
const toastStore = useToastStore();
const { items, subtotal, tax, total, loading } = storeToRefs(cartStore);

const isOpen = ref(false);
const selectedMethod = ref("");
const cashReceived = ref(0);
const paymentRef = ref("");

const change = computed(() => {
  if (selectedMethod.value === "CASH" && cashReceived.value > total.value) {
    return cashReceived.value - total.value;
  }
  return 0;
});

const canProcess = computed(() => {
  if (!selectedMethod.value) return false;
  if (selectedMethod.value === "CASH") {
    return cashReceived.value >= total.value;
  }
  return paymentRef.value.trim().length > 0;
});

function selectMethod(method) {
  selectedMethod.value = method;
}

function open() {
  isOpen.value = true;
  selectedMethod.value = "";
  cashReceived.value = 0;
  paymentRef.value = "";
}

function close() {
  isOpen.value = false;
}

async function processPayment() {
  try {
    // Store current cart info for receipt
    const receiptData = {
      items: [...items.value],
      subtotal: subtotal.value,
      tax: tax.value,
      total: total.value,
      paymentMethod: selectedMethod.value,
      cashReceived: cashReceived.value,
      change: change.value,
    };

    // Create order first
    const order = await cartStore.createOrder();

    // Then process payment
    await cartStore.processPayment(
      order.id,
      selectedMethod.value,
      cashReceived.value,
      paymentRef.value
    );

    // Close payment modal
    close();

    // Show success message
    toastStore.success(
      `Pembayaran ${formatCurrency(receiptData.total)} Berhasil!`
    );

    // Open receipt modal
    if (window.openReceiptModal) {
      window.openReceiptModal({
        order: order,
        ...receiptData,
      });
    }
  } catch (err) {
    toastStore.error(err.message);
  }
}

// Expose open method
defineExpose({ open });

// Global event listener
if (typeof window !== "undefined") {
  window.openPaymentModal = open;
}
</script>
