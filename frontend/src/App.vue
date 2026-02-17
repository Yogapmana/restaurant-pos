<template>
  <div class="h-full flex flex-col relative">
    <!-- Toast Notifications -->
    <ToastContainer />

    <!-- Show header only when authenticated -->
    <AppHeader v-if="isAuthenticated" />

    <!-- Main Content -->
    <main class="flex-1 flex overflow-hidden min-h-0">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>

    <!-- Payment Modal -->
    <PaymentModal />

    <!-- Receipt Modal -->
    <ReceiptModal />

    <!-- Product Form Modal -->
    <ProductFormModal />

    <!-- Report Export Modal -->
    <ReportExportModal />

    <!-- Processing Overlay -->
    <ProcessingOverlay />
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, computed, watch } from "vue";
import { storeToRefs } from "pinia";
import { useProductStore, useAuthStore, useWebSocketStore } from "@/stores";
import AppHeader from "@/components/AppHeader.vue";
import ToastContainer from "@/components/ToastContainer.vue";
import PaymentModal from "@/components/PaymentModal.vue";
import ReceiptModal from "@/components/ReceiptModal.vue";
import ProductFormModal from "@/components/ProductFormModal.vue";
import ReportExportModal from "@/components/ReportExportModal.vue";
import ProcessingOverlay from "@/components/ProcessingOverlay.vue";

const productStore = useProductStore();
const authStore = useAuthStore();
const websocketStore = useWebSocketStore();
const { isAuthenticated } = storeToRefs(authStore);

onMounted(async () => {
  if (isAuthenticated.value) {
    await productStore.fetchCategories();
    await productStore.fetchProducts();
    websocketStore.connect();
  }
});

// Watch for auth changes
watch(isAuthenticated, (newVal) => {
  if (newVal) {
    websocketStore.connect();
  } else {
    websocketStore.disconnect();
  }
});

onUnmounted(() => {
  websocketStore.disconnect();
});
</script>
