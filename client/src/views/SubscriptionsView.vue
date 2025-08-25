<script setup lang="ts">
import MainLayout from "@/layouts/MainLayout.vue";
import Profile from "../components/Profile.vue";
import musk from "../assets/musk.png";
</script>

<template>
  <MainLayout>
    <div class="subscriptions-container">
      <div class="header-text">
        <h2>
          <p>Начать читать</p>
          <div class="line"></div>
        </h2>
      </div>

      <div class="profiles">
        <Profile :avatar-link="musk" first-name="Elon" last-name="Musk" username="@elonmusk" />
      </div>
    </div>
  </MainLayout>
</template>

<style scoped lang="less">
.subscriptions-container {
  margin: 0 20px;

  .header-text {
    display: flex;
    flex-direction: column;
    justify-content: start;
    align-items: center;
    h2 {
      display: inline-flex;
      flex-direction: column;
      justify-content: flex-start;
      align-items: center;
      font-weight: 300;
      font-size: 28px;
      line-height: 1em;

      .line {
        margin-top: 3px;
        height: 6px;
        width: 110%;
        background: #ffc700;
        border-radius: 65px;
      }
    }
  }

  .profiles {
    margin-top: 20px;
  }
}
</style>
