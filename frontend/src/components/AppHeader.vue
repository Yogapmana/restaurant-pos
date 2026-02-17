<template>
  <header class="bg-white/80 backdrop-blur-md border-b border-gray-200/50 h-16 flex-none z-30 sticky top-0">
    <div class="h-full px-4 lg:px-6 flex items-center justify-between">
      <!-- Logo -->
      <div class="flex items-center gap-3">
        <div
          class="bg-gradient-to-br from-primary-500 to-primary-700 w-9 h-9 lg:w-10 lg:h-10 rounded-xl flex items-center justify-center shadow-glow shadow-primary-500/30"
        >
          <i class="fa-solid fa-leaf text-white text-lg"></i>
        </div>
        <h1 class="font-heading font-bold text-lg lg:text-xl text-gray-800 tracking-tight">
          Resto<span class="text-primary-600">POS</span>
          <span class="text-xs font-semibold text-gray-400 ml-1 bg-gray-100 px-1.5 py-0.5 rounded-full hidden sm:inline-block">PRO</span>
        </h1>
      </div>

      <!-- Desktop Navigation -->
      <nav class="hidden md:flex items-center gap-1 bg-gray-100/50 p-1.5 rounded-xl border border-gray-200/50">
        <router-link to="/" custom v-slot="{ isActive, navigate }">
          <button
            @click="navigate"
            :class="[
              'px-4 py-2 rounded-lg text-sm font-semibold transition-all flex items-center gap-2',
              isActive
                ? 'bg-white text-primary-700 shadow-sm ring-1 ring-gray-200/50'
                : 'text-gray-500 hover:text-gray-900 hover:bg-gray-200/50',
            ]"
          >
            <i class="fa-solid fa-cash-register"></i>
            Kasir
          </button>
        </router-link>
        <router-link to="/orders" custom v-slot="{ isActive, navigate }">
          <button
            @click="navigate"
            :class="[
              'px-4 py-2 rounded-lg text-sm font-semibold transition-all flex items-center gap-2',
              isActive
                ? 'bg-white text-primary-700 shadow-sm ring-1 ring-gray-200/50'
                : 'text-gray-500 hover:text-gray-900 hover:bg-gray-200/50',
            ]"
          >
            <i class="fa-solid fa-receipt"></i>
            Pesanan
          </button>
        </router-link>
        <router-link
          v-if="isAdmin"
          to="/admin"
          custom
          v-slot="{ isActive, navigate }"
        >
          <button
            @click="navigate"
            :class="[
              'px-4 py-2 rounded-lg text-sm font-semibold transition-all flex items-center gap-2',
              isActive
                ? 'bg-white text-primary-700 shadow-sm ring-1 ring-gray-200/50'
                : 'text-gray-500 hover:text-gray-900 hover:bg-gray-200/50',
            ]"
          >
            <i class="fa-solid fa-chart-pie"></i>
            Admin
          </button>
        </router-link>
      </nav>

      <!-- User & Mobile Toggle -->
      <div class="flex items-center gap-3 lg:gap-4">
        <div class="text-right hidden lg:block">
          <p class="text-sm font-semibold text-gray-800 leading-tight">{{ userName }}</p>
          <p class="text-[10px] font-bold text-primary-600 uppercase tracking-wider">{{ userRole }}</p>
        </div>
        
        <!-- User Avatar -->
        <div class="relative group hidden md:block">
          <div
            class="w-9 h-9 lg:w-10 lg:h-10 bg-gradient-to-br from-primary-500 to-primary-600 rounded-full flex items-center justify-center text-white text-sm font-bold shadow-md cursor-pointer border-2 border-white ring-2 ring-gray-100"
          >
            {{ userInitials }}
          </div>
          <div
            class="absolute right-0 top-full mt-2 w-48 bg-white rounded-xl shadow-xl border border-gray-100 py-1 opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all z-50 transform origin-top-right scale-95 group-hover:scale-100"
          >
            <div class="px-4 py-3 border-b border-gray-50 bg-gray-50/50 rounded-t-xl">
              <p class="text-sm font-semibold text-gray-800">{{ userName }}</p>
              <p class="text-xs text-gray-500">{{ userRole }}</p>
            </div>
            <button
              @click="handleLogout"
              class="w-full px-4 py-3 text-left text-sm text-red-600 hover:bg-red-50 flex items-center gap-2 font-medium transition-colors rounded-b-xl"
            >
              <i class="fa-solid fa-right-from-bracket"></i>
              Logout
            </button>
          </div>
        </div>

        <!-- Mobile Menu Button -->
        <button 
          @click="showMobileMenu = !showMobileMenu"
          class="md:hidden w-10 h-10 flex items-center justify-center bg-gray-100 rounded-xl text-gray-600 hover:bg-gray-200 transition"
        >
          <i class="fa-solid fa-bars text-lg"></i>
        </button>
      </div>
    </div>

    <!-- Mobile Menu Dropdown -->
    <div 
      v-if="showMobileMenu"
      class="absolute top-16 left-0 right-0 bg-white border-b border-gray-200 shadow-lg md:hidden p-4 flex flex-col gap-2 animate-fade-in"
    >
      <div class="flex items-center gap-3 p-3 bg-gray-50 rounded-xl mb-2">
        <div class="w-10 h-10 bg-primary-600 rounded-full flex items-center justify-center text-white font-bold">
          {{ userInitials }}
        </div>
        <div>
          <p class="font-bold text-gray-800">{{ userName }}</p>
          <p class="text-xs text-gray-500 uppercase">{{ userRole }}</p>
        </div>
      </div>

      <router-link to="/" custom v-slot="{ isActive, navigate }">
        <button @click="navigate($event); showMobileMenu = false" :class="['w-full text-left px-4 py-3 rounded-xl font-medium flex items-center gap-3', isActive ? 'bg-primary-50 text-primary-700' : 'text-gray-600 hover:bg-gray-50']">
          <i class="fa-solid fa-cash-register w-5 text-center"></i> Kasir
        </button>
      </router-link>
      <router-link to="/orders" custom v-slot="{ isActive, navigate }">
        <button @click="navigate($event); showMobileMenu = false" :class="['w-full text-left px-4 py-3 rounded-xl font-medium flex items-center gap-3', isActive ? 'bg-primary-50 text-primary-700' : 'text-gray-600 hover:bg-gray-50']">
          <i class="fa-solid fa-receipt w-5 text-center"></i> Pesanan
        </button>
      </router-link>
      <router-link v-if="isAdmin" to="/admin" custom v-slot="{ isActive, navigate }">
        <button @click="navigate($event); showMobileMenu = false" :class="['w-full text-left px-4 py-3 rounded-xl font-medium flex items-center gap-3', isActive ? 'bg-primary-50 text-primary-700' : 'text-gray-600 hover:bg-gray-50']">
          <i class="fa-solid fa-chart-pie w-5 text-center"></i> Admin
        </button>
      </router-link>
      
      <div class="h-px bg-gray-100 my-1"></div>
      
      <button @click="handleLogout" class="w-full text-left px-4 py-3 rounded-xl font-medium flex items-center gap-3 text-red-600 hover:bg-red-50">
        <i class="fa-solid fa-right-from-bracket w-5 text-center"></i> Logout
      </button>
    </div>
  </header>
</template>

<script setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { storeToRefs } from "pinia";
import { useAuthStore } from "@/stores/authStore";

const router = useRouter();
const authStore = useAuthStore();
const { user } = storeToRefs(authStore);

const showMobileMenu = ref(false);

const isAdmin = computed(() => user.value?.role === "ADMIN");
const userName = computed(() => user.value?.name || "Guest");
const userRole = computed(() =>
  user.value?.role === "ADMIN" ? "Admin" : "Kasir",
);
const userInitials = computed(() => {
  const name = user.value?.name || "G";
  return name
    .split(" ")
    .map((n) => n[0])
    .slice(0, 2)
    .join("")
    .toUpperCase();
});

function handleLogout() {
  authStore.logout();
  router.push("/login");
  showMobileMenu.value = false;
}
</script>
