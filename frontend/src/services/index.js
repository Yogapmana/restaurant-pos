import api from "./api";

export const categoryService = {
  getAll() {
    return api.get("/categories");
  },

  getById(id) {
    return api.get(`/categories/${id}`);
  },

  create(data) {
    return api.post("/categories", data);
  },

  update(id, data) {
    return api.put(`/categories/${id}`, data);
  },

  delete(id) {
    return api.delete(`/categories/${id}`);
  },
};

export const productService = {
  getAll() {
    return api.get("/products");
  },

  getById(id) {
    return api.get(`/products/${id}`);
  },

  getByCategory(categoryId) {
    return api.get(`/products/category/${categoryId}`);
  },

  getLowStock(threshold = 10) {
    return api.get(`/products/low-stock?threshold=${threshold}`);
  },

  create(data) {
    return api.post("/products", data);
  },

  update(id, data) {
    return api.put(`/products/${id}`, data);
  },

  updateStock(id, stock) {
    return api.patch(`/products/${id}/stock`, { stock });
  },

  addStock(id, amount) {
    return api.post(`/products/${id}/restock`, { amount });
  },

  delete(id) {
    return api.delete(`/products/${id}`);
  },
};

export const orderService = {
  getAll() {
    return api.get("/orders");
  },

  getById(id) {
    return api.get(`/orders/${id}`);
  },

  getPending() {
    return api.get("/orders/pending");
  },

  create(data) {
    return api.post("/orders", data);
  },

  processPayment(id, paymentData) {
    return api.post(`/orders/${id}/pay`, paymentData);
  },

  cancel(id) {
    return api.patch(`/orders/${id}/cancel`);
  },
};

export const reportService = {
  getDashboard() {
    return api.get("/reports/dashboard");
  },

  getSales(startDate, endDate) {
    return api.get(
      `/reports/sales?start_date=${startDate}&end_date=${endDate}`
    );
  },

  getProducts(startDate, endDate, limit = 10) {
    return api.get(
      `/reports/products?start_date=${startDate}&end_date=${endDate}&limit=${limit}`
    );
  },

  getStock() {
    return api.get("/reports/stock");
  },
};
