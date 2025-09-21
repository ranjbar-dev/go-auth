<template>
  <div class="mini-app">
    <NuxtRouteAnnouncer />
    
    <!-- Header -->
    <header class="app-header">
      <h1>🚀 Telegram Mini App</h1>
      <div v-if="user" class="user-info">
        Hello, {{ user.first_name }}!
      </div>
    </header>

    <!-- Main Content -->
    <main class="app-main">
      <div class="status-card">
        <div class="status-indicator" :class="{ 'connected': isConnected }"></div>
        <p>{{ connectionStatus }}</p>
      </div>

      <div class="features">
        <div class="feature-card" @click="showUserInfo">
          <h3>👤 User Info</h3>
          <p>View your Telegram profile information</p>
        </div>

        <div class="feature-card" @click="testHaptic">
          <h3>📳 Haptic Feedback</h3>
          <p>Test device vibration</p>
        </div>

        <div class="feature-card" @click="showAlert">
          <h3>⚠️ Show Alert</h3>
          <p>Display a native alert</p>
        </div>

        <div class="feature-card" @click="toggleTheme">
          <h3>🎨 Toggle Theme</h3>
          <p>Switch between light and dark themes</p>
        </div>
      </div>

      <!-- User Details Modal -->
      <div v-if="showUserDetails" class="modal" @click="closeModal">
        <div class="modal-content" @click.stop>
          <h3>User Information</h3>
          <div v-if="user">
            <p><strong>Name:</strong> {{ user.first_name }} {{ user.last_name || '' }}</p>
            <p><strong>Username:</strong> @{{ user.username || 'Not set' }}</p>
            <p><strong>ID:</strong> {{ user.id }}</p>
            <p><strong>Language:</strong> {{ user.language_code || 'Not set' }}</p>
            <p><strong>Premium:</strong> {{ user.is_premium ? 'Yes' : 'No' }}</p>
          </div>
          <button @click="closeModal" class="close-btn">Close</button>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'

// Reactive state
const user = ref(null)
const isConnected = ref(false)
const showUserDetails = ref(false)
const tg = ref(null)

// Computed properties
const connectionStatus = computed(() => {
  return isConnected.value ? 'Connected to Telegram' : 'Connecting...'
})

// Methods
const initTelegramWebApp = () => {
  if (typeof window !== 'undefined' && window.Telegram?.WebApp) {
    tg.value = window.Telegram.WebApp
    
    // Initialize the WebApp
    tg.value.ready()
    
    // Get user data
    if (tg.value.initDataUnsafe?.user) {
      user.value = tg.value.initDataUnsafe.user
    }
    
    // Apply theme
    applyTelegramTheme()
    
    // Set as connected
    isConnected.value = true
    
    // Expand the WebApp
    tg.value.expand()
    
    console.log('Telegram WebApp initialized:', tg.value)
  } else {
    console.log('Running outside Telegram WebApp environment')
    // For testing outside Telegram
    user.value = {
      id: 123456789,
      first_name: 'Test',
      last_name: 'User',
      username: 'testuser',
      language_code: 'en',
      is_premium: false
    }
    isConnected.value = true
  }
}

const applyTelegramTheme = () => {
  if (!tg.value) return
  
  const theme = tg.value.themeParams
  const root = document.documentElement
  
  if (theme.bg_color) root.style.setProperty('--tg-bg-color', theme.bg_color)
  if (theme.text_color) root.style.setProperty('--tg-text-color', theme.text_color)
  if (theme.hint_color) root.style.setProperty('--tg-hint-color', theme.hint_color)
  if (theme.link_color) root.style.setProperty('--tg-link-color', theme.link_color)
  if (theme.button_color) root.style.setProperty('--tg-button-color', theme.button_color)
  if (theme.button_text_color) root.style.setProperty('--tg-button-text-color', theme.button_text_color)
  if (theme.secondary_bg_color) root.style.setProperty('--tg-secondary-bg-color', theme.secondary_bg_color)
}

const showUserInfo = () => {
  showUserDetails.value = true
}

const closeModal = () => {
  showUserDetails.value = false
}

const testHaptic = () => {
  if (tg.value?.HapticFeedback) {
    tg.value.HapticFeedback.impactOccurred('medium')
  }
}

const showAlert = () => {
  if (tg.value) {
    tg.value.showAlert('Hello from Mini App!')
  } else {
    alert('Hello from Mini App!')
  }
}

const toggleTheme = () => {
  if (tg.value) {
    // This would typically be handled by Telegram itself
    console.log('Theme toggle requested')
  }
}

// Lifecycle
onMounted(() => {
  // Wait for Telegram script to load
  if (typeof window !== 'undefined') {
    if (window.Telegram?.WebApp) {
      initTelegramWebApp()
    } else {
      // Wait for script to load
      const checkTelegram = setInterval(() => {
        if (window.Telegram?.WebApp) {
          clearInterval(checkTelegram)
          initTelegramWebApp()
        }
      }, 100)
      
      // Stop checking after 5 seconds
      setTimeout(() => {
        clearInterval(checkTelegram)
        if (!isConnected.value) {
          initTelegramWebApp() // Initialize with test data
        }
      }, 5000)
    }
  }
})
</script>

<style scoped>
:root {
  --tg-bg-color: #ffffff;
  --tg-text-color: #000000;
  --tg-hint-color: #999999;
  --tg-link-color: #2481cc;
  --tg-button-color: #2481cc;
  --tg-button-text-color: #ffffff;
  --tg-secondary-bg-color: #f1f1f1;
}

.mini-app {
  min-height: 100vh;
  background: var(--tg-bg-color);
  color: var(--tg-text-color);
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
}

.app-header {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid var(--tg-secondary-bg-color);
}

.app-header h1 {
  margin: 0 0 10px 0;
  font-size: 24px;
  font-weight: bold;
}

.user-info {
  color: var(--tg-hint-color);
  font-size: 14px;
}

.app-main {
  padding: 20px;
}

.status-card {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 15px;
  background: var(--tg-secondary-bg-color);
  border-radius: 12px;
  margin-bottom: 20px;
}

.status-indicator {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #ff6b6b;
  transition: background 0.3s ease;
}

.status-indicator.connected {
  background: #51cf66;
}

.features {
  display: grid;
  gap: 15px;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
}

.feature-card {
  padding: 20px;
  background: var(--tg-secondary-bg-color);
  border-radius: 12px;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border: 2px solid transparent;
}

.feature-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  border-color: var(--tg-button-color);
}

.feature-card h3 {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
}

.feature-card p {
  margin: 0;
  color: var(--tg-hint-color);
  font-size: 14px;
}

.modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 20px;
}

.modal-content {
  background: var(--tg-bg-color);
  padding: 30px;
  border-radius: 16px;
  max-width: 400px;
  width: 100%;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
}

.modal-content h3 {
  margin: 0 0 20px 0;
  text-align: center;
}

.modal-content p {
  margin: 8px 0;
  font-size: 14px;
}

.close-btn {
  width: 100%;
  padding: 12px;
  margin-top: 20px;
  background: var(--tg-button-color);
  color: var(--tg-button-text-color);
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: opacity 0.2s ease;
}

.close-btn:hover {
  opacity: 0.8;
}

/* Responsive design */
@media (max-width: 480px) {
  .app-header {
    padding: 15px;
  }
  
  .app-main {
    padding: 15px;
  }
  
  .features {
    grid-template-columns: 1fr;
  }
  
  .modal {
    padding: 10px;
  }
}
</style>
