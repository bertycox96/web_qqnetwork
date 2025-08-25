<script setup lang="ts">
import Loader from "vue-spinner/src/RotateLoader.vue";
</script>

<template>
  <div class="loader">
    <Loader />
  </div>
</template>

<style scoped lang="less">
.loader {
  margin: 30px 0;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
