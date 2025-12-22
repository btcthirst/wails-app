<script setup lang="ts">
import { ref } from 'vue'
import Login from './components/Login.vue'
import Register from './components/Register.vue'

const isLoggedIn = ref(false)
const showRegister = ref(false)

function onLoginSuccess(token: string) {
  console.log('Logged in with token:', token)
  isLoggedIn.value = true
}

function onRegisterSuccess(token: string) {
  console.log('Registered with token:', token)
  isLoggedIn.value = true
}
</script>

<template>
  <div class="container">
    <div v-if="!isLoggedIn">
      <Register v-if="showRegister" @register-success="onRegisterSuccess" @go-to-login="showRegister = false" />
      <Login v-else @login-success="onLoginSuccess" @go-to-register="showRegister = true" />
    </div>
    <div v-else class="dashboard">
      <h1>Dashboard</h1>
      <p>Welcome to OSBB Accounting!</p>
    </div>
  </div>
</template>

<style scoped>
.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
}
.logo:hover {
  filter: drop-shadow(0 0 2em #e80000aa);
}
.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>
