<script setup lang="ts">
import LeftSidebar from "../components/LeftSidebar.vue";
import RightSidebar from "../components/RightSidebar.vue";

import searchIcon from "../assets/icons/search.png";
</script>

<template>
  <div class="container">
    <LeftSidebar class="left-sidebar"></LeftSidebar>
    <div class="center-content">
      <div class="search">
        <img :src="searchIcon" alt="search icon" />
        <input placeholder="Поиск в QQ" />
      </div>
      <div class="slot"><slot></slot></div>
    </div>

    <RightSidebar class="right-sidebar"></RightSidebar>
  </div>
</template>

<style scoped lang="less">
.container {
  max-width: 1440px;
  margin: auto;
  padding: 15px 32px;
  display: grid;
  grid-template-columns: 300px 1fr 300px;

  .center-content {
    margin: 0 20px;
    display: flex;
    justify-content: flex-start;
    flex-direction: column;
    align-items: center;

    .search {
      width: 100%;
      height: 57px;

      margin-bottom: 25px;

      background: #f4f4f4;
      border: 1px solid #ffffff;
      border-radius: 82px;

      display: flex;
      flex-direction: row;
      justify-content: start;
      align-items: center;
      

      img {
        cursor: pointer;
        width: 25px;
        height: 25px;
        margin-left: 20px;
        margin-right: 30px;
      }

      input {
        background: none;
        text-decoration: none;
        border: none;
        font-size: 22px;
        height: 24px;
        width: 80%;
        font-family: "Open Sans", sans-serif;

        &:placeholder-shown {
          font-weight: 300;
        }

        &:focus {
          outline: none;
          background: none;
          text-decoration: none;
          border: none;
        }
      }
    }
  }
}

.slot {
  width: 100%;
}
</style>
