<template>
  <div class="page">
    <h1>{{ $t('about.title') }}</h1>
    <p>{{ $t('about.version') }}</p>
    <p>{{ $t('about.description') }}</p>
  </div>
</template>

<style scoped>
.page {
  padding: 2rem;
  height: 100%;
  overflow-y: auto;
  box-sizing: border-box;
}
</style>
