<script setup lang="ts">
import { useThemeStore } from '@/stores/theme'
import Sidebar from '@/components/Sidebar.vue'

const theme = useThemeStore()
</script>

<template>
  <div class="app-container">
    <Sidebar />
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  background: var(--color-background);
  color: var(--color-text);
}

.main-content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
</style>
