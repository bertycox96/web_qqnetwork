<script setup lang="ts">
import { ref } from "vue";
import { RouterLink } from "vue-router";

import home from "../assets/icons/home.png";
import subscriptions from "../assets/icons/subscriptions.png";
import profile from "../assets/icons/profile.png";
import more from "../assets/icons/more.png";
import exit from "../assets/icons/exit.png";
import logo from "../assets/logo.png";

const listData = ref([
  {
    text: "Главная",
    icon: home,
    to: "/",
  },
  {
    text: "Подписки",
    icon: subscriptions,
    to: "/subscriptions",
  },
  {
    text: "Профиль",
    icon: profile,
    to: "/profile",
  },
  {
    text: "Еще",
    icon: more,
    to: "/",
  },
  {
    text: "Выход",
    icon: exit,
    to: "/exit",
  },
]);
</script>

<template>
  <div class="leftside-container">
    <!-- <img :src="logo" alt="logo" class="logo" /> -->

    <nav>
      <RouterLink v-for="link of listData" :to="link.to" class="link" active-class="active">
        <!-- <img :src="link.icon" :alt="link.text" class="icon" /> -->
        <div>{{ link.text }}</div>
      </RouterLink>
    </nav>

    <button>Qуqнуть</button>
  </div>
</template>

<style scoped lang="less">
.leftside-container {
  display: flex;
  flex-direction: column;
  justify-content: start;

  .logo {
    width: 100px;
  }

  nav {
    margin-top: 83px;
  }

  button {
    cursor: pointer;
    margin: auto;
    margin-top: 30px;
    align-self: center;
    width: 227px;
    height: 67px;
    background: #ffc700;
    border: none;
    border-radius: 33.5px;
    font-size: 22px;
    font-weight: bold;
    line-height: 27px;
    color: #ffffff;
    font-family: "Open Sans", sans-serif;

    &:hover {
      background: darken(#ffc700, 4%);
    }
  }
}

.link {
  height: 65px;
  margin-bottom: 10px;
  border-radius: 30px;
  display: flex;
  flex-direction: row;
  justify-content: flex-start;
  align-items: center;
  .icon {
    padding-left: 10px;
    width: 60px;
    object-fit: none;
  }

  div {
    padding: 0 5px;
    font-size: 30px;
    margin-left: 35px;
  }

  &:hover {
    background: rgb(226, 226, 226);
  }

  &.active {
    font-weight: bold;
  }
}
</style>
