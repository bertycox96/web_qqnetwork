<script setup lang="ts">
import { RouterView } from "vue-router";
</script>

<template>
  <RouterView />
</template>

<style>
@import url("https://fonts.googleapis.com/css?family=Open Sans:100,100i,200,200i,300,400&display=swap");
@import url("../node_modules/toaster-js/default.css");

.toast * {
  background: rgb(67, 67, 67) !important;
  color: #fff;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: "Open Sans", sans-serif;
  color: #000;
}

a {
  text-decoration: none;
  color: #000;
}
</style>
