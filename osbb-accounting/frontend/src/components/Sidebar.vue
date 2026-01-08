<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <nav class="sidebar">
    <div class="logo">
      {{ $t('app.name') }}
    </div>
    <ul class="nav-links">
      <li>
        <RouterLink to="/" active-class="active">{{ $t('nav.home') }}</RouterLink>
      </li>
      <li>
        <RouterLink to="/import" active-class="active">{{ $t('nav.import') }}</RouterLink>
      </li>
      <li>
        <RouterLink to="/settings" active-class="active">{{ $t('nav.settings') }}</RouterLink>
      </li>
      <li>
        <RouterLink to="/about" active-class="active">{{ $t('nav.about') }}</RouterLink>
      </li>
    </ul>
  </nav>
</template>

<style scoped>
.sidebar {
  width: 250px;
  height: 100vh;
  background-color: #2c3e50;
  color: white;
  display: flex;
  flex-direction: column;
  padding: 1rem;
}

.logo {
  font-size: 1.5rem;
  font-weight: bold;
  margin-bottom: 2rem;
  text-align: center;
}

.nav-links {
  list-style: none;
  padding: 0;
  margin: 0;
}

.nav-links li {
  margin-bottom: 0.5rem;
}

.nav-links a {
  display: block;
  padding: 0.75rem 1rem;
  color: #ecf0f1;
  text-decoration: none;
  border-radius: 4px;
  transition: background-color 0.2s;
}

.nav-links a:hover {
  background-color: #34495e;
}

.nav-links a.active {
  background-color: #42b983;
  color: white;
}
</style>
