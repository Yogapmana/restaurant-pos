<template>
  <div
    class="w-full h-full flex items-center justify-center bg-gradient-to-br from-slate-100 via-gray-50 to-primary-50 p-4 overflow-auto relative"
  >
    <!-- Decor bg -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
        <div class="absolute -top-40 -right-40 w-96 h-96 bg-primary-200/30 rounded-full blur-3xl opacity-50"></div>
        <div class="absolute -bottom-40 -left-40 w-96 h-96 bg-blue-200/30 rounded-full blur-3xl opacity-50"></div>
    </div>

    <div class="w-full max-w-md relative z-10">
      <!-- Logo -->
      <div class="text-center mb-8">
        <div
          class="inline-flex items-center justify-center w-16 h-16 bg-gradient-to-br from-primary-500 to-primary-700 rounded-2xl shadow-glow shadow-primary-500/40 mb-4 transform rotate-3 hover:rotate-0 transition-transform duration-300"
        >
          <i class="fa-solid fa-leaf text-white text-3xl"></i>
        </div>
        <h1 class="text-3xl font-heading font-bold text-slate-800 tracking-tight">
          Resto<span class="text-primary-600">POS</span><span class="text-lg text-slate-400 font-normal ml-1">Pro</span>
        </h1>
        <p class="text-slate-500 mt-2 text-sm font-medium">Sistem Kasir Modern & Cepat</p>
      </div>

      <!-- Login Card -->
      <div class="bg-white/80 backdrop-blur-xl rounded-3xl shadow-soft p-8 border border-white/50">
        <h2 class="text-xl font-bold text-slate-800 mb-6 text-center">
          Selamat Datang Kembali
        </h2>

        <form @submit.prevent="handleLogin">
          <!-- Username -->
          <div class="mb-5">
            <label
              class="block text-sm font-semibold text-slate-700 mb-2"
              for="username"
            >
              Username
            </label>
            <div class="relative group">
              <i
                class="fa-solid fa-user absolute left-4 top-1/2 -translate-y-1/2 text-slate-400 group-focus-within:text-primary-500 transition-colors"
              ></i>
              <input
                id="username"
                v-model="username"
                type="text"
                class="w-full pl-11 pr-4 py-3.5 border border-slate-200 rounded-xl bg-slate-50/50 focus:bg-white focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 outline-none transition-all placeholder:text-slate-400"
                placeholder="Masukkan username"
                required
              />
            </div>
          </div>

          <!-- Password -->
          <div class="mb-8">
            <label
              class="block text-sm font-semibold text-slate-700 mb-2"
              for="password"
            >
              Password
            </label>
            <div class="relative group">
              <i
                class="fa-solid fa-lock absolute left-4 top-1/2 -translate-y-1/2 text-slate-400 group-focus-within:text-primary-500 transition-colors"
              ></i>
              <input
                id="password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                class="w-full pl-11 pr-12 py-3.5 border border-slate-200 rounded-xl bg-slate-50/50 focus:bg-white focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 outline-none transition-all placeholder:text-slate-400"
                placeholder="Masukkan password"
                required
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 focus:outline-none"
              >
                <i
                  :class="
                    showPassword ? 'fa-solid fa-eye-slash' : 'fa-solid fa-eye'
                  "
                ></i>
              </button>
            </div>
          </div>

          <!-- Error Message -->
          <div
            v-if="error"
            class="mb-6 p-4 bg-red-50 border border-red-100 rounded-xl text-red-600 text-sm flex items-start gap-3 animate-fade-in"
          >
            <i class="fa-solid fa-circle-exclamation mt-0.5"></i>
            <span>{{ error }}</span>
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-gradient-to-r from-primary-600 to-primary-500 hover:from-primary-700 hover:to-primary-600 disabled:from-slate-300 disabled:to-slate-400 text-white py-3.5 px-4 rounded-xl font-bold shadow-lg shadow-primary-500/30 hover:shadow-primary-500/50 transition-all transform hover:-translate-y-0.5 active:scale-95 flex items-center justify-center gap-2"
          >
            <span v-if="loading">
              <i class="fa-solid fa-circle-notch animate-spin"></i>
              Login...
            </span>
            <span v-else>
              Login Sekarang <i class="fa-solid fa-arrow-right text-sm"></i>
            </span>
          </button>
        </form>

        <!-- Demo Credentials -->
        <div class="mt-8 pt-6 border-t border-slate-100">
          <p class="text-center text-xs font-semibold text-slate-400 uppercase tracking-wider mb-4">Akun Demo</p>
          <div class="grid grid-cols-2 gap-4">
            <button
              type="button"
              @click="fillDemo('admin', 'admin123')"
              class="px-4 py-2.5 bg-white hover:bg-slate-50 border border-slate-200 hover:border-primary-200 rounded-xl text-sm font-medium text-slate-600 hover:text-primary-700 transition-all flex items-center justify-center gap-2 shadow-sm"
            >
              <i class="fa-solid fa-user-tie text-slate-400"></i> Admin
            </button>
            <button
              type="button"
              @click="fillDemo('kasir', 'kasir123')"
              class="px-4 py-2.5 bg-white hover:bg-slate-50 border border-slate-200 hover:border-primary-200 rounded-xl text-sm font-medium text-slate-600 hover:text-primary-700 transition-all flex items-center justify-center gap-2 shadow-sm"
            >
              <i class="fa-solid fa-cash-register text-slate-400"></i> Kasir
            </button>
          </div>
        </div>
      </div>
      
      <p class="text-center text-slate-400 text-xs mt-8 font-medium">
        &copy; 2026 Dapur Bunda Bahagia. All rights reserved.
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "@/stores/authStore";

const router = useRouter();
const authStore = useAuthStore();

const username = ref("");
const password = ref("");
const showPassword = ref(false);
const loading = ref(false);
const error = ref("");

function fillDemo(user, pass) {
  username.value = user;
  password.value = pass;
}

async function handleLogin() {
  loading.value = true;
  error.value = "";

  try {
    await authStore.login(username.value, password.value);

    // Redirect based on role
    if (authStore.isAdmin) {
      router.push("/admin");
    } else {
      router.push("/");
    }
  } catch (err) {
    error.value = err.message || "Login gagal. Periksa username dan password.";
  } finally {
    loading.value = false;
  }
}
</script>
