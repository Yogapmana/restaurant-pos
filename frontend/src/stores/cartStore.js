import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { orderService } from "@/services";
import { useProductStore } from "./productStore";

const TAX_RATE = 0.11; // 11% PPN

export const useCartStore = defineStore("cart", () => {
  const items = ref([]);
  const customerName = ref("");
  const loading = ref(false);
  const error = ref(null);
  const lastOrder = ref(null);

  // Computed
  const totalItems = computed(() =>
    items.value.reduce((sum, item) => sum + item.quantity, 0)
  );

  const subtotal = computed(() =>
    items.value.reduce((sum, item) => sum + item.price * item.quantity, 0)
  );

  const tax = computed(() => subtotal.value * TAX_RATE);

  const total = computed(() => subtotal.value + tax.value);

  const isEmpty = computed(() => items.value.length === 0);

  // Actions
  function addItem(product) {
    const existingItem = items.value.find(
      (item) => item.product_id === product.id
    );

    if (existingItem) {
      // Check stock
      if (existingItem.quantity >= product.stock) {
        throw new Error(`Stok ${product.name} tidak mencukupi`);
      }
      existingItem.quantity++;
    } else {
      if (product.stock <= 0) {
        throw new Error(`Stok ${product.name} habis`);
      }
      items.value.push({
        product_id: product.id,
        name: product.name,
        price: product.price,
        quantity: 1,
        stock: product.stock,
      });
    }
  }

  function updateQuantity(productId, change) {
    const item = items.value.find((i) => i.product_id === productId);
    if (!item) return;

    const newQuantity = item.quantity + change;

    if (newQuantity <= 0) {
      removeItem(productId);
    } else if (newQuantity > item.stock) {
      throw new Error("Mencapai batas stok!");
    } else {
      item.quantity = newQuantity;
    }
  }

  function removeItem(productId) {
    const index = items.value.findIndex((i) => i.product_id === productId);
    if (index !== -1) {
      items.value.splice(index, 1);
    }
  }

  function clearCart() {
    items.value = [];
    customerName.value = "";
  }

  async function createOrder() {
    if (isEmpty.value) {
      throw new Error("Keranjang kosong");
    }

    loading.value = true;
    error.value = null;

    try {
      const orderData = {
        customer_name: customerName.value || "Guest",
        items: items.value.map((item) => ({
          product_id: item.product_id,
          quantity: item.quantity,
        })),
      };

      const response = await orderService.create(orderData);
      lastOrder.value = response.data;
      return response.data;
    } catch (err) {
      error.value = err.message;
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function processPayment(
    orderId,
    method,
    cashReceived = 0,
    paymentRef = ""
  ) {
    loading.value = true;
    error.value = null;

    try {
      const paymentData = {
        method: method,
        cash_received: cashReceived,
        payment_ref: paymentRef,
      };

      const response = await orderService.processPayment(orderId, paymentData);

      // Refresh products to update stock
      const productStore = useProductStore();
      await productStore.fetchProducts();

      clearCart();
      return response.data;
    } catch (err) {
      error.value = err.message;
      throw err;
    } finally {
      loading.value = false;
    }
  }

  return {
    items,
    customerName,
    loading,
    error,
    lastOrder,
    totalItems,
    subtotal,
    tax,
    total,
    isEmpty,
    addItem,
    updateQuantity,
    removeItem,
    clearCart,
    createOrder,
    processPayment,
  };
});
