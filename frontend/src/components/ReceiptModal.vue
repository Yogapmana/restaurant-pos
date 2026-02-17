<template>
  <Transition name="fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      @click.self="close"
    >
      <div
        class="bg-white rounded-2xl shadow-2xl max-w-sm w-full transform transition-all overflow-hidden"
      >
        <!-- Receipt Content - Printable -->
        <div id="receipt-content" class="p-6 bg-white">
          <!-- Header -->
          <div
            class="text-center border-b border-dashed border-gray-300 pb-4 mb-4"
          >
            <h2 class="text-xl font-bold text-gray-800">Dapur Bunda Bahagia</h2>
            <p class="text-xs text-gray-500 mt-1">
              Jl. Contoh No. 123, Jakarta
            </p>
            <p class="text-xs text-gray-500">Telp: (021) 123-4567</p>
          </div>

          <!-- Order Info -->
          <div class="text-sm mb-4">
            <div class="flex justify-between">
              <span class="text-gray-500">Invoice:</span>
              <span class="font-medium">{{ order?.invoice_id }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">Tanggal:</span>
              <span class="font-medium">{{
                formatDateTime(order?.created_at)
              }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">Kasir:</span>
              <span class="font-medium">{{ cashierName }}</span>
            </div>
          </div>

          <!-- Divider -->
          <div class="border-t border-dashed border-gray-300 my-3"></div>

          <!-- Items -->
          <div class="space-y-2 mb-4">
            <div
              v-for="item in items"
              :key="item.product_id"
              class="flex justify-between text-sm"
            >
              <div>
                <span>{{ item.name }}</span>
                <span class="text-gray-400 ml-1">x{{ item.quantity }}</span>
              </div>
              <span>{{ formatCurrency(item.price * item.quantity) }}</span>
            </div>
          </div>

          <!-- Divider -->
          <div class="border-t border-dashed border-gray-300 my-3"></div>

          <!-- Totals -->
          <div class="space-y-1 text-sm">
            <div class="flex justify-between">
              <span class="text-gray-500">Subtotal:</span>
              <span>{{ formatCurrency(subtotal) }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">Pajak (11%):</span>
              <span>{{ formatCurrency(tax) }}</span>
            </div>
            <div
              class="flex justify-between font-bold text-base pt-2 border-t border-gray-200"
            >
              <span>TOTAL:</span>
              <span>{{ formatCurrency(total) }}</span>
            </div>
          </div>

          <!-- Payment Info -->
          <div class="mt-4 p-3 bg-gray-50 rounded-lg text-sm">
            <div class="flex justify-between">
              <span class="text-gray-500">Metode:</span>
              <span class="font-medium">{{ paymentMethod }}</span>
            </div>
            <div v-if="cashReceived > 0" class="flex justify-between">
              <span class="text-gray-500">Tunai:</span>
              <span>{{ formatCurrency(cashReceived) }}</span>
            </div>
            <div
              v-if="change > 0"
              class="flex justify-between text-teal-600 font-medium"
            >
              <span>Kembalian:</span>
              <span>{{ formatCurrency(change) }}</span>
            </div>
          </div>

          <!-- Footer -->
          <div
            class="text-center mt-6 pt-4 border-t border-dashed border-gray-300"
          >
            <p class="text-sm text-gray-600">
              Terima kasih atas kunjungan Anda!
            </p>
            <p class="text-xs text-gray-400 mt-1">
              Simpan struk ini sebagai bukti pembayaran
            </p>
          </div>
        </div>

        <!-- Action Buttons - Not Printed -->
        <div
          class="p-4 bg-gray-50 border-t border-gray-200 flex gap-3 print:hidden"
        >
          <button
            @click="close"
            class="flex-1 px-4 py-2 border border-gray-200 rounded-xl text-gray-600 hover:bg-gray-100 transition"
          >
            Tutup
          </button>
          <button
            @click="printReceipt"
            class="flex-1 px-4 py-2 bg-teal-600 text-white rounded-xl hover:bg-teal-700 transition flex items-center justify-center gap-2"
          >
            <i class="fa-solid fa-print"></i>
            Cetak Struk
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { ref, computed } from "vue";
import { storeToRefs } from "pinia";
import { useAuthStore } from "@/stores/authStore";
import { formatCurrency } from "@/utils/helpers";

const authStore = useAuthStore();
const { userName: cashierName } = storeToRefs(authStore);

const isOpen = ref(false);
const order = ref(null);
const items = ref([]);
const subtotal = ref(0);
const tax = ref(0);
const total = ref(0);
const paymentMethod = ref("");
const cashReceived = ref(0);
const change = ref(0);

function formatDateTime(date) {
  if (!date) return "-";
  return new Date(date).toLocaleString("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function open(data) {
  order.value = data.order;
  items.value = data.items;
  subtotal.value = data.subtotal;
  tax.value = data.tax;
  total.value = data.total;
  paymentMethod.value = data.paymentMethod === "CASH" ? "Tunai" : "Kartu";
  cashReceived.value = data.cashReceived || 0;
  change.value = data.change || 0;
  isOpen.value = true;
}

function close() {
  isOpen.value = false;
}

function printReceipt() {
  window.print();
}

defineExpose({ open });

// Global access
if (typeof window !== "undefined") {
  window.openReceiptModal = open;
}
</script>

<style>
@media print {
  body * {
    visibility: hidden;
  }
  #receipt-content,
  #receipt-content * {
    visibility: visible;
  }
  #receipt-content {
    position: absolute;
    left: 0;
    top: 0;
    width: 80mm;
  }
}
</style>
