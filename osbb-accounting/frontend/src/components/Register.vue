<script setup lang="ts">
import { ref } from 'vue'
import { AuthService } from '../../bindings/osbb-accounting/internal/service'

const username = ref('')
const password = ref('')
const error = ref('')

const emit = defineEmits(['register-success', 'go-to-login'])

async function register() {
  try {
    const token = await AuthService.Register(username.value, password.value)
    if (token) {
      emit('register-success', token)
    } else {
      error.value = 'Registration failed'
    }
  } catch (e) {
    error.value = 'Registration failed: ' + e
  }
}
</script>

<template>
  <div class="register-container">
    <h2>Register</h2>
    <form @submit.prevent="register">
      <div class="form-group">
        <label for="username">Username</label>
        <input id="username" v-model="username" type="text" required />
      </div>
      <div class="form-group">
        <label for="password">Password</label>
        <input id="password" v-model="password" type="password" required />
      </div>
      <button type="submit">Register</button>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
    <p class="login-link">
      Already have an account? <a href="#" @click.prevent="emit('go-to-login')">Login here</a>
    </p>
  </div>
</template>

<style scoped>
.register-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  background-color: #2c3e50;
  color: white;
}

.form-group {
  margin-bottom: 1rem;
}

label {
  display: block;
  margin-bottom: 0.5rem;
}

input {
  padding: 0.5rem;
  border-radius: 4px;
  border: 1px solid #ccc;
}

button {
  padding: 0.5rem 1rem;
  background-color: #42b983;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

button:hover {
  background-color: #3aa876;
}

.error {
  color: #ff6b6b;
  margin-top: 1rem;
}

.login-link {
  margin-top: 1rem;
}

.login-link a {
  color: #42b983;
  text-decoration: none;
}

.login-link a:hover {
  text-decoration: underline;
}
</style>
