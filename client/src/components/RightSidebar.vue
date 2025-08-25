<script setup lang="ts">
import musk from "../assets/musk.png";
import gates from "../assets/gates.png";
import eventMock from "../assets/dateMock.png";
import { ref } from "vue";

const list = ref([
  { icon: musk, name: "Elon Musk", username: "@elonmusk" },
  { icon: gates, name: "Bill Gates", username: "@billgates" },
  { icon: gates, name: "Elon Musk", username: "@elonmusk" },
  { icon: musk, name: "Bill Gates", username: "@billgates" },
]);
</script>

<template>
  <div>
    <div class="rightside-container">
      <span id="int">Интересные</span>
      <div class="interesting">
        <div class="profile" v-for="profile of list">
          <img :src="profile.icon" :alt="profile.name" />
          <div class="description">
            <span class="name">{{ profile.name }}</span> <br />
            <span class="username">{{ profile.username }}</span>
          </div>
        </div>
      </div>

      <div class="events"><img :src="eventMock" alt="" /></div>
    </div>
  </div>
</template>

<style scoped lang="less">

#int{
  margin-top: 30px;
  margin-left: 100px;
  font-size: 21px;
}
.rightside-container {
  display: flex;
  flex-direction: column;
  justify-content: start;
  align-content: center;

  .interesting {
    // border: 1px solid #ffc700;
    border-radius: 15px;
    margin-left: 20px;
    padding: 20px 30px;
    margin-top: 10px;

    .profile {
      margin-bottom: 20px;
      display: flex;
      flex-direction: row;
      justify-content: start;
      align-items: center;

      img {
        margin-right: 20px;
        width: 70px;
        height: 70px;
        object-fit: cover;
        border-radius: 50%;
      }

      .name {
        font-size: 22px;
      }

      .username {
        color: #848484;
        font-size: 16px;
      }
    }
  }

  .events {
    margin-top: 10px;
    // border: 1px solid #ffc700;
    border-radius: 15px;
    margin-left: 20px;

    img {
      padding: 13px;
      margin: auto;
    }
  }
}
</style>
